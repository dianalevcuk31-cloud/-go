package types

import "time"

// Информация о ноде (агенте), которую агент шлёт контроллеру в heartbeat
type NodeInfo struct {
	ID       string    `json:"id"`
	Addr     string    `json:"addr"`      // например "http://10.0.0.2:9090"
	LastSeen time.Time `json:"last_seen"`
}

// Запрос от контроллера агенту на запуск реплики
type SpawnRequest struct {
	ReplicaID string `json:"replica_id"`
	Service   string `json:"service"` // имя сервиса, например "worker"
	Config    []byte `json:"config"`  // конфиг, полученный контроллером из S3
}

// Статус одной реплики
type ReplicaStatus struct {
	ID        string    `json:"id"`
	NodeID    string    `json:"node_id"`
	State     string    `json:"state"` // "running" / "stopped"
	StartedAt time.Time `json:"started_at"`
	CPU       float64   `json:"cpu"`   // простая метрика нагрузки 0..100
}

// Ответ ручки /status контроллера
type ClusterStatus struct {
	Nodes    []NodeInfo                `json:"nodes"`
	Services map[string]*ServiceStatus `json:"services"`
}

type ServiceStatus struct {
	Desired  int             `json:"desired"`
	Replicas []ReplicaStatus `json:"replicas"`
}