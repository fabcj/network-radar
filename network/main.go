package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/gorilla/websocket"
)

type NetworkEvent struct {
	SourceIP string `json:"source_ip"`
	DestIP   string `json:"dest_ip"`
	Protocol string `json:"protocol"`
	IPData   `json:"ip_data"`
}

type IPData struct {
	City  string  `json:"city"`
	Org   string  `json:"org"`
	State string  `json:"state"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
}

var (
	packetChan = make(chan NetworkEvent, 100)
	ipCache    = make(map[string]IPData)
	cacheMutex sync.RWMutex 
)

var deviceName string = "wlp1s0"
var baseURL string = "http://ip-api.com/json/"

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func HandlePacket(packet gopacket.Packet) {
	ipv4Layer := packet.Layer(layers.LayerTypeIPv4)
	tcpLayer := packet.Layer(layers.LayerTypeTCP)
	udpLayer := packet.Layer(layers.LayerTypeUDP)

	if ipv4Layer != nil {
		ipv4, _ := ipv4Layer.(*layers.IPv4)

		var data IPData
		var publicIP string

		if !ipv4.SrcIP.IsPrivate() {
			publicIP = ipv4.SrcIP.String()
		} else if !ipv4.DstIP.IsPrivate() {
			publicIP = ipv4.DstIP.String()
		}

		if publicIP != "" {
			data = GetIPData(publicIP)
		} else {
			data = IPData{
				City:  "Local Network",
				Org:   "Internal",
				State: "Local",
			}
		}

		event := NetworkEvent{
			SourceIP: ipv4.SrcIP.String(),
			DestIP:   ipv4.DstIP.String(),
			IPData:   data,
		}

		if tcpLayer != nil {
			event.Protocol = "TCP"
		} else if udpLayer != nil {
			event.Protocol = "UDP"
		} else {
			event.Protocol = "OTHER"
		}

		select {
		case packetChan <- event:
		default:
		}
	}
}

// GetIPData using in memory cache
func GetIPData(ip string) IPData {
	// Check Cache	
	cacheMutex.RLock()
	cachedData, exists := ipCache[ip]
	cacheMutex.RUnlock()

	if exists {
		return cachedData
	}

	fullURL := baseURL + ip
	
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fullURL)
	if err != nil {
		log.Printf("API request failed for %s: %v", ip, err)
		return IPData{City: "Unknown", Org: "Unknown", State: "Unknown"}
	}
	defer resp.Body.Close()

	var data IPData
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&data); err != nil {
		log.Printf("Failed to decode JSON for %s: %v", ip, err)
		return IPData{City: "Unknown", Org: "Unknown", State: "Unknown"}
	}

	// Save new data
	cacheMutex.Lock()
	ipCache[ip] = data
	cacheMutex.Unlock()

	return data
}

func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer ws.Close()

	fmt.Println("React frontend connected!")
	for {
		event := <-packetChan
		fmt.Println("Sending to React:", event.DestIP)
		err := ws.WriteJSON(event)
		if err != nil {
			fmt.Println("Client disconnected")
			break
		}
	}
}

func main() {
	handle, err := pcap.OpenLive(deviceName, 1600, true, pcap.BlockForever)
	if err != nil {
		log.Fatalf("Error opening device %s: %v", deviceName, err)
	}
	defer handle.Close()

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	fmt.Println("Successfully listening on:", deviceName, "...")

	go func() {
		for packet := range packetSource.Packets() {
			// For debugging
			// fmt.Println("Packet!")
			HandlePacket(packet)
		}
	}()

    http.HandleFunc("/ws", HandleWebSocket)
    http.ListenAndServe(":2020", nil)
}