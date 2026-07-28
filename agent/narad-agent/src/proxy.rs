use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use tokio::net::{TcpListener, TcpStream};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tracing::{error, info, warn};

pub struct LocalProxy {
    bind_addr: String,
    routes: Arc<Mutex<HashMap<String, String>>>,
}

impl LocalProxy {
    pub fn new(bind_addr: &str) -> Self {
        Self {
            bind_addr: bind_addr.to_string(),
            routes: Arc::new(Mutex::new(HashMap::new())),
        }
    }

    pub fn add_route(&self, service_name: &str, target: &str) {
        let mut routes = self.routes.lock().unwrap();
        routes.insert(service_name.to_string(), target.to_string());
        info!("Proxy route: {} → {}", service_name, target);
    }

    pub fn remove_route(&self, service_name: &str) {
        let mut routes = self.routes.lock().unwrap();
        routes.remove(service_name);
    }

    pub async fn start(&self) -> Result<(), String> {
        let listener = TcpListener::bind(&self.bind_addr)
            .await
            .map_err(|e| format!("Failed to bind proxy: {}", e))?;

        info!("Local proxy listening on {}", self.bind_addr);
        let routes = self.routes.clone();

        tokio::spawn(async move {
            loop {
                match listener.accept().await {
                    Ok((mut stream, _addr)) => {
                        let routes = routes.clone();
                        tokio::spawn(async move {
                            // Read first line to determine target service
                            let mut buf = [0u8; 4096];
                            match stream.read(&mut buf).await {
                                Ok(n) if n > 0 => {
                                    let data = String::from_utf8_lossy(&buf[..n]);
                                    let first_line = data.lines().next().unwrap_or("");
                                    
                                    // Extract host from HTTP Host header or first line
                                    let parts: Vec<&str> = first_line.split_whitespace().collect();
                                    let host = if parts.len() >= 2 {
                                        parts[1].trim_start_matches("http://").trim_start_matches("https://")
                                    } else {
                                        ""
                                    };

                                    // Resolve service name
                                    let service_name = host.split('/').next().unwrap_or(host);
                                    let target = {
                                        let routes = routes.lock().unwrap();
                                        routes.get(service_name).cloned()
                                    };
                                    
                                    if let Some(target) = target {
                                        info!("Proxy: {} → {}", service_name, target);
                                        
                                        // Forward to target
                                        match TcpStream::connect(target).await {
                                            Ok(mut upstream) => {
                                                upstream.write_all(&buf[..n]).await.ok();
                                                
                                                // Bidirectional copy
                                                let (mut sr, mut sw) = stream.split();
                                                let (mut _ur, mut uw) = upstream.split();
                                                
                                                tokio::select! {
                                                    _ = tokio::io::copy(&mut sr, &mut uw) => {}
                                                    _ = tokio::io::copy(&mut _ur, &mut sw) => {}
                                                }
                                            }
                                            Err(e) => {
                                                error!("Proxy upstream connect failed: {}", e);
                                                let _ = stream.write_all(b"HTTP/1.1 502 Bad Gateway\r\n\r\n").await;
                                            }
                                        }
                                    } else {
                                        warn!("Proxy: no route for {}", service_name);
                                        let _ = stream.write_all(b"HTTP/1.1 404 Not Found\r\n\r\n").await;
                                    }
                                }
                                _ => {}
                            }
                        });
                    }
                    Err(e) => {
                        error!("Proxy accept error: {}", e);
                    }
                }
            }
        });

        Ok(())
    }

    pub fn list_routes(&self) -> Vec<(String, String)> {
        self.routes.lock().unwrap().iter().map(|(k, v)| (k.clone(), v.clone())).collect()
    }
}
