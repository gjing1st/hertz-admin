package entity

type Config struct {
	BaseModel

	Name   string `json:"name" gorm:"column:name;uniqueIndex:key_name;comment:key;type:varchar(64);NOT NULL;"`
	Value  string `json:"value" gorm:"column:value;comment:value;type:varchar(255);"`
	Status int    `json:"status" form:"status" gorm:"column:status;default:1;comment:状态;"`
}

func (Config) TableName() string {
	return "config"
}
