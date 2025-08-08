package model


import (
"github.com/gogf/gf/v2/util/gmeta"
)


// DemoGenClassInfoRes is the golang structure for table demo_gen_class.
type ResearchWrittenWorksInfoRes struct {
    gmeta.Meta   `orm:"table:research_written_works"`
    Id       uint         `orm:"id,primary" json:"id"`    // Classificationid
    ClassName    string         `orm:"class_name" json:"className"`    // Classification name
}




type ResearchWrittenWorksListRes struct{
    Id  uint   `json:"id"`
    ClassName  string   `json:"className"`
}
