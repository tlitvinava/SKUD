package models

import (
	"time"
)

// =====================================================
// ENUM типы (соответствуют русским ENUM в PostgreSQL)
// =====================================================

type ControllerArchitecture string

const (
	ArchArchitectural ControllerArchitecture = "архитектурный"
	ArchNetwork       ControllerArchitecture = "сетевой"
	ArchHybrid        ControllerArchitecture = "гибридный"
)

type InterfaceType string

const (
	InterfaceWired    InterfaceType = "проводной"
	InterfaceWireless InterfaceType = "беспроводной"
)

type ConnectionInterface string

const (
	ConnEthernet ConnectionInterface = "ethernet"
	ConnRS485    ConnectionInterface = "rs485"
	ConnCAN      ConnectionInterface = "can"
	ConnWiFi     ConnectionInterface = "wi-fi"
)

type ControllerType string

const (
	CtrlDoor   ControllerType = "дверь"
	CtrlLocker ControllerType = "шкаф"
)

type ReaderType string

const (
	ReaderMifare      ReaderType = "mifare"
	ReaderTouchMemory ReaderType = "touch_memory"
	ReaderNone        ReaderType = "отсутствует"
)

type ReaderFunction string

const (
	ReaderFuncStandard ReaderFunction = "стандартный"
	ReaderFuncSwallow  ReaderFunction = "глоталка"
	ReaderFuncNotSet   ReaderFunction = "не задано"
)

type LockType string

const (
	LockTimeUnlock LockType = "разблокировка на время"
	LockImpulse    LockType = "импульсный"
	LockNone       LockType = "отсутствует"
)

type SensorType string

const (
	SensorNormallyClosed SensorType = "нормально-замкнутый"
	SensorNormallyOpen   SensorType = "нормально-разомкнутый"
	SensorNotSet         SensorType = "не задано"
)

type IndicatorType string

const (
	IndicatorLCD          IndicatorType = "жки"
	IndicatorSevenSegment IndicatorType = "семисегментный"
	IndicatorNotSet       IndicatorType = "не задано"
)

type ControllerStatus string

const (
	StatusOnline  ControllerStatus = "онлайн"
	StatusOffline ControllerStatus = "офлайн"
	StatusError   ControllerStatus = "ошибка"
)

type AccessPointDirection string

const (
	DirectionIn  AccessPointDirection = "вход"
	DirectionOut AccessPointDirection = "выход"
)

type CardStatus string

const (
	CardFree     CardStatus = "свободна"
	CardAssigned CardStatus = "у сотрудника"
	CardBlocked  CardStatus = "заблокирована"
	CardExpired  CardStatus = "просрочена"
)

type LockerStatus string

const (
	LockerOpen  LockerStatus = "открыт"
	LockerClose LockerStatus = "закрыт"
)

type GraphCondition string

const (
	ConditionWeekday GraphCondition = "будни"
	ConditionWeekend GraphCondition = "выходные"
	ConditionHoliday GraphCondition = "праздничные"
	ConditionDaily   GraphCondition = "ежедневно"
)

type UserRole string

const (
	RoleADMIN UserRole = "ADMIN"
	RoleUSER  UserRole = "USER"
)

type CabinetAction string

const (
	ActionOpen  CabinetAction = "открытие"
	ActionClose CabinetAction = "закрытие"
)

// =====================================================
// МОДЕЛИ (таблицы)
// =====================================================

type Graph struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:100;not null" json:"name"`
	Condition    GraphCondition `gorm:"type:graph_condition_enum;default:'ежедневно'" json:"condition_type"`
	StartDate    time.Time      `gorm:"type:date;not null" json:"start_date"`
	EndDate      *time.Time     `gorm:"type:date" json:"end_date"`
	WeekdayStart *string        `gorm:"type:time" json:"weekday_start"`
	WeekdayEnd   *string        `gorm:"type:time" json:"weekday_end"`
	WeekendStart *string        `gorm:"type:time" json:"weekend_start"`
	WeekendEnd   *string        `gorm:"type:time" json:"weekend_end"`
	CreatedAt    time.Time      `json:"created_at"`
}

type Organization struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100;unique;not null" json:"name"`
	GraphID   *uint     `json:"graph_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Employee struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	FullName       string    `gorm:"size:150;not null" json:"full_name"`
	Email          string    `gorm:"size:100;unique;not null" json:"email"`
	HashedPassword string    `gorm:"size:255;not null" json:"-"`
	Role           UserRole  `gorm:"type:user_role_enum;default:'USER'" json:"role"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	OrganizationID *uint     `json:"organization_id"`
	CreatedAt      time.Time `json:"created_at"`
}

type Controller struct {
	ID                  uint                    `gorm:"primaryKey" json:"id"`
	Name                string                  `gorm:"size:100;not null" json:"name"`
	Manufacturer        *string                 `gorm:"size:100" json:"manufacturer"`
	Architecture        *ControllerArchitecture `gorm:"type:controller_architecture" json:"architecture"`
	InterfaceType       *InterfaceType          `gorm:"type:interface_type" json:"interface_type"`
	ConnectionInterface *ConnectionInterface    `gorm:"type:connection_interface" json:"connection_interface"`
	IPAddress           string                  `gorm:"type:inet;not null;unique" json:"ip_address"`
	Port                int                     `gorm:"default:80" json:"port"`
	Note                *string                 `gorm:"type:text" json:"note"`
	ControllerType      ControllerType          `gorm:"type:controller_type_enum;not null" json:"controller_type"`
	ReaderType          ReaderType              `gorm:"type:reader_type_enum;default:'mifare'" json:"reader_type"`
	ReaderFunction      ReaderFunction          `gorm:"type:reader_function_enum;default:'стандартный'" json:"reader_function"`
	LockType            LockType                `gorm:"type:lock_type_enum;default:'разблокировка на время'" json:"lock_type"`
	SensorType          SensorType              `gorm:"type:sensor_type_enum;default:'нормально-замкнутый'" json:"sensor_type"`
	IndicatorType       IndicatorType           `gorm:"type:indicator_type_enum;default:'жки'" json:"indicator_type"`
	RelayWorkTime       int                     `gorm:"default:5000" json:"relay_work_time"`
	CardApplyTimeout    int                     `gorm:"default:2000" json:"card_apply_timeout"`
	Status              ControllerStatus        `gorm:"type:controller_status_enum;default:'офлайн'" json:"status"`
	LastSeen            *time.Time              `json:"last_seen"`
	CreatedAt           time.Time               `json:"created_at"`
}

type Zone struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	Name                string    `gorm:"size:100;not null" json:"name"`
	OrganizationID      uint      `json:"organization_id"`
	Description         *string   `gorm:"type:text" json:"description"`
	AntiPassbackEnabled bool      `gorm:"default:false" json:"anti_passback_enabled"`
	EmergencyUnlock     bool      `gorm:"default:false" json:"emergency_unlock"`
	CreatedAt           time.Time `json:"created_at"`
}

type Door struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"size:100;not null" json:"name"`
	ControllerID   uint      `json:"controller_id"`
	Address        int       `json:"address"`
	RelayWorkTime  int       `gorm:"default:5000" json:"relay_work_time"`
	IntervalTime   int       `gorm:"default:2000" json:"interval_time"`
	OrganizationID uint      `json:"organization_id"`
	FromZoneID     *uint     `json:"from_zone_id"`
	ToZoneID       *uint     `json:"to_zone_id"`
	IPAddress      *string   `gorm:"type:inet" json:"ip_address"`
	Port           *int      `json:"port"`
	AutoCloseDelay int       `gorm:"default:3" json:"auto_close_delay"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type AccessPoint struct {
	ID           uint                 `gorm:"primaryKey" json:"id"`
	Name         string               `gorm:"size:100;not null" json:"name"`
	Direction    AccessPointDirection `gorm:"type:access_point_direction;not null" json:"direction"`
	DoorID       uint                 `json:"door_id"`
	ReaderNumber int                  `json:"reader_number"`
	RelayNumber  *int                 `json:"relay_number"`
	CreatedAt    time.Time            `json:"created_at"`
}

type AccessCard struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	CardCode     string     `gorm:"size:50;unique;not null" json:"card_code"`
	Status       CardStatus `gorm:"type:card_status_enum;default:'свободна'" json:"status"`
	EmployeeID   *uint      `gorm:"unique" json:"employee_id"`
	AttachedDate *time.Time `gorm:"type:date" json:"attached_date"`
	IsMasterCard bool       `gorm:"default:false" json:"is_master_card"`
	ExpiresAt    *time.Time `json:"expires_at"`
	AccessLevel  int        `gorm:"default:1;check:access_level BETWEEN 1 AND 10" json:"access_level"`
	CreatedAt    time.Time  `json:"created_at"`
}

type Locker struct { // <-- Шкаф (был Cabinet)
	ID                 uint         `gorm:"primaryKey" json:"id"`
	LockerNumber       int          `json:"locker_number"`
	ControllerID       *uint        `json:"controller_id"`
	Status             LockerStatus `gorm:"type:cabinet_status_enum;default:'закрыт'" json:"status"`
	CurrentVisitorName *string      `gorm:"size:150" json:"current_visitor_name"`
	CurrentCardID      *uint        `json:"current_card_id"`
	LastAccessTime     *time.Time   `json:"last_access_time"`
	CreatedAt          time.Time    `json:"created_at"`
}

type AccessLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AccessPointID *uint     `json:"access_point_id"`
	CardID        *uint     `json:"card_id"`
	EmployeeID    *uint     `json:"employee_id"`
	AccessTime    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"access_time"`
	Granted       bool      `json:"granted"`
	Reason        *string   `gorm:"type:text" json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}

type LockerLog struct { // <-- Лог шкафа (был CabinetLog)
	ID          uint          `gorm:"primaryKey" json:"id"`
	LockerID    uint          `json:"locker_id"`
	CardID      *uint         `json:"card_id"`
	VisitorName *string       `gorm:"size:150" json:"visitor_name"`
	Action      CabinetAction `gorm:"type:cabinet_action_enum;not null" json:"action"`
	ActionTime  time.Time     `gorm:"default:CURRENT_TIMESTAMP" json:"action_time"`
	Granted     bool          `json:"granted"`
	CreatedAt   time.Time     `json:"created_at"`
}
