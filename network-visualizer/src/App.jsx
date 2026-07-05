import React, { useState, useEffect, useRef } from 'react';
import Globe from 'react-globe.gl';

export default function App() {
    const [arcsData, setArcsData] = useState([]);
    const [endpoints, setEndpoints] = useState([]);
    const globeEl = useRef();

    const myLat = parseFloat(import.meta.env.VITE_MY_LAT) || 0;
    const myLng = parseFloat(import.meta.env.VITE_MY_LNG) || 0;

    useEffect(() => {
        const ws = new window.WebSocket('ws://localhost:2020/ws');

        ws.onmessage = (event) => {
            const packet = JSON.parse(event.data);
            const { protocol, ip_data } = packet;
            
            if (ip_data && ip_data.lat && ip_data.lon) {
                const targetLat = Number(ip_data.lat);
                const targetLng = Number(ip_data.lon);

                const newArc = {
                    id: Math.random().toString(),
                    startLat: myLat,
                    startLng: myLng,
                    endLat: targetLat,
                    endLng: targetLng,
                    color: protocol === "UDP" ? '#ff7b72' : '#79c0ff'
                };

                setArcsData((prev) => {
                    const updatedArcs = [...prev, newArc];
                    if (updatedArcs.length > 40) updatedArcs.shift(); 
                    return updatedArcs;
                });

                setEndpoints((prev) => {
                    // 2. Check against the cleaned numbers to prevent deduplication slip-ups
                    const alreadyExists = prev.some(p => p.lat === targetLat && p.lng === targetLng);
                    if (alreadyExists) return prev;

                    const newEndpoint = {
                        lat: targetLat,
                        lng: targetLng,
                        label: `${ip_data.org || "Unknown"} (${ip_data.city || "Unknown"})`
                    };

                    const updatedEndpoints = [...prev, newEndpoint];
                    if (updatedEndpoints.length > 30) updatedEndpoints.shift();
                    return updatedEndpoints;
                });
            }
      };

      return () => ws.close(); // Clean up WebSocket on component unmount
    }, [myLat, myLng]);

    return (
        <div style={{ backgroundColor: '#000011', minHeight: '100vh', display: 'flex', flexDirection: 'column', alignItems: 'center', fontFamily: 'monospace' }}>
            <h2 style={{ color: '#c9d1d9', marginTop: '20px', zIndex: 10 }}>
                Live Network Radar
            </h2>
            
            {/* Legend */}
            <div style={{ display: 'flex', gap: '20px', marginBottom: '10px', zIndex: 10 }}>
                <span style={{ color: '#79c0ff', fontWeight: 'bold' }}>■ TCP Traffic</span>
                <span style={{ color: '#ff7b72', fontWeight: 'bold' }}>■ UDP Traffic</span>
            </div>

            {/* 3D Globe Container */}
            <div style={{ cursor: 'grab', border: '1px solid #30363d', borderRadius: '50%', overflow: 'hidden', boxShadow: '0 0 20px rgba(121, 192, 255, 0.2)' }}>
                <Globe
                  ref={globeEl}
                  globeImageUrl="//unpkg.com/three-globe/example/img/earth-dark.jpg"
                  
                  // Arcs
                  arcsData={arcsData}
                  arcColor={'color'}
                  arcDashLength={0.4}
                  arcDashGap={0.2}
                  arcDashAnimateTime={1500}
                  arcsTransitionDuration={0}
                  
                  // Points (Fixed and Visual Boost)
                  pointsData={endpoints}
                  pointLat="lat"
                  pointLng="lng"
                  pointLabel="label"
                  pointRadius={0.7}              // Bumped up slightly so it stands out
                  pointColor={() => '#ffffff'}   // FIX: Valid 6-character neon cyan hex code
                  pointAltitude={0.01}           // Hovered slightly off the globe surface to prevent clipping
                  
                  backgroundColor="#000011"
                  width={800}
                  height={800}
              />
            </div>
        </div>
    );
}