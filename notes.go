package dao

const TableNameNotes = "notes"

type Note struct {
	ID          int32  `gorm:"column:id; type:integer; not null; autoIncrement" json:"id"`
	Title       string `gorm:"column :title; type: string; not null;" json:"title"`
	Description string `gorm:"column :description; type: string; not null;" json:"description"`
	Color       string `gorm:"column :color; type: string; not null;" json:"color"`
}

func (*Note) TableName() string {
	return TableNameNotes
}
