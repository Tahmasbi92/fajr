package model


import (
    "github.com/gogf/gf/v2/os/gtime"
    "github.com/gogf/gf/v2/util/gmeta"
)


// DemoGenInfoRes is the golang structure for table demo_gen.
type ResearchInfoRes struct {
    gmeta.Meta   `orm:"table:research"`
    Id       uint         `orm:"id,primary" json:"id"`   
    Type    string         `orm:"type" json:"type"`    
	LinkedType  *LinkedResearchResearchWrittenWorks  `orm:"with:id=type" json:"linkedType"`
    Subject    string         `orm:"subject" json:"subject"`
	Group    string         `orm:"group" json:"group"`
	LinkedGroup  *LinkedResearchResearchWrittenWorks  `orm:"with:id=group" json:"linkedGroup"`
	Publisher    string         `orm:"publisher" json:"publisher"`
    Date    *gtime.Time         `orm:"date" json:"date"`   
	File    string         `orm:"file" json:"file"`   
    Image    string         `orm:"image" json:"image"`    
    CreatedAt    *gtime.Time         `orm:"created_at" json:"createdAt"`   
    UpdatedAt    *gtime.Time         `orm:"updated_at" json:"updatedAt"`    
    DeletedAt    *gtime.Time         `orm:"deleted_at" json:"deletedAt"`   
    CreatedBy    uint64         `orm:"created_by" json:"createdBy"`    
    UpdatedBy    uint64         `orm:"updated_by" json:"updatedBy"`    
    Confirmed1By    string         `orm:"confirmed1by" json:"confirmed1By"`   
    Confirmed1At    *gtime.Time         `orm:"confirmed2_at" json:"confirmed1At"`   
    Confirmed2By    string         `orm:"confirmed2by" json:"confirmed2By"`   
    Confirmed2At    *gtime.Time         `orm:"confirmed1_at" json:"confirmed2At"`   
	Score    string         `orm:"score" json:"score"`
}


type LinkedResearchResearchWrittenWorks struct {
    gmeta.Meta   `orm:"table:research_written_works"`
    Id    uint         `orm:"id" json:"id"`  
    ClassName    string         `orm:"class_name" json:"className"`  
}


type ResearchListRes struct{
    Id  uint   `json:"id"`
    Type  string   `json:"type"`
	LinkedType  *LinkedResearchResearchWrittenWorks  `orm:"with:id=type" json:"linkedType"`
	Subject  string   `json:"subject"`
	Group  string   `json:"group"`
	LinkedGroup  *LinkedResearchResearchWrittenWorks  `orm:"with:id=group" json:"linkedGroup"`
	Publisher  string   `json:"Publisher"`
    Date  *gtime.Time   `json:"date"`
    CreatedAt  *gtime.Time   `json:"createdAt"`
    CreatedBy  uint64   `json:"createdBy"`
    Confirmed1By  string   `json:"confirmed1By"`
	Confirmed1At  *gtime.Time   `json:"confirmed1At"`
	Confirmed2By  string   `json:"confirmed2By"`
    Confirmed2At  *gtime.Time   `json:"confirmed2At"`
	Score  string   `json:"Score"`
}
