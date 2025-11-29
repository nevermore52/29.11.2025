package models

type CheckLinkResult struct {
	Url 	string 				`json:"url"`
	Status 	string				`json:"status"`
}

type ReqLinks struct {
	Links 	[]string			`json:"links"`
}

type RespLinks struct {
	Result 	[]CheckLinkResult 	`json:"links"`
	LinksId	int					`json:"links_num"`
}

type LinkList struct {
	Id		int					`json:"links_num"`
	Results	[]CheckLinkResult	`json:"results"`
}

type ReqLists struct {
	ListId 	[]int				`json:"links_list"`
}
