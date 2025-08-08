package research


import (
"github.com/gogf/gf/v2/frame/g"
commonApi "github.com/tiger1103/gfast/v3/api/v1/common"
"github.com/tiger1103/gfast/v3/internal/app/research/model"
)
// DemoGenClassSearchReq paging request parameters
type ResearchWrittenWorksSearchReq struct {
    g.Meta   `path:"/list" tags:"Classification Information" method:"get" summary:"Classification Information List"`
    ClassName  string `p:"className"` //Classification name
    commonApi.PageReq
    commonApi.Author
}
// DemoGenClassSearchRes list return results
type ResearchWrittenWorksSearchRes struct {
    g.Meta `mime:"application/json"`
    commonApi.ListRes
    List []*model.ResearchWrittenWorksListRes `json:"list"`
}
// DemoGenClassAddReq add operation request parameters
type ResearchWrittenWorksAddReq struct {
    g.Meta   `path:"/add" tags:"Classification Information" method:"post" summary:"Add classification information"`
    commonApi.Author
    ClassName  string   `p:"className" v:"required#Classification name cannot be empty"`
}
// DemoGenClassAddRes add operation return result
type ResearchWrittenWorksAddRes  struct {
    commonApi.EmptyRes
}
// DemoGenClassEditReq modify operation request parameters
type ResearchWrittenWorksEditReq struct {
    g.Meta   `path:"/edit" tags:"Classification Information" method:"put" summary:"Edit classification information"`
    commonApi.Author
    Id    uint  `p:"id" v:"required#Primary keyIDcannot be empty"`
    ClassName  string `p:"className" v:"required#The category name cannot be empty"`
}
// DemoGenClassEditRes modify operation return result
type ResearchWrittenWorksEditRes  struct {
    commonApi.EmptyRes
}
// DemoGenClassGetReq Get a data request
type ResearchWrittenWorksGetReq struct {
    g.Meta `path:"/get" tags:"category information" method:"get" summary:"Get category information"`
    commonApi.Author
    Id    uint `p:"id" v:"required#Primary key required"` //Get by primary key
}
// DemoGenClassGetRes Get a data result
type ResearchWrittenWorksGetRes struct {
    g.Meta `mime:"application/json"`
    *model.ResearchWrittenWorksInfoRes
}
// DemoGenClassDeleteReq Delete data request
type ResearchWrittenWorksDeleteReq struct {
    g.Meta `path:"/delete" tags:"Classification Information" method:"delete" summary:"Delete Classification Information"`
    commonApi.Author
    Ids    []uint `p:"ids" v:"required#Primary key required"` //Delete by primary key
}
// DemoGenClassDeleteRes deletes data and returns
type ResearchWrittenWorksDeleteRes struct {
    commonApi.EmptyRes
}
