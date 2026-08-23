package model

import "time"

// Core 冰芯：古气候研究的一根钻孔岩芯。
type Core struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Site          string     `json:"site"`
	TopDepthCM    float64    `json:"top_depth_cm"`
	BottomDepthCM float64    `json:"bottom_depth_cm"`
	Status        CoreStatus `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
}

// NewCore 构造一根冰芯，校验深度区间。
func NewCore(name, site string, top, bottom float64) (*Core, error) {
	if name == "" {
		return nil, NewInvalidInput("冰芯名称不能为空")
	}
	if site == "" {
		return nil, NewInvalidInput("采样地点不能为空")
	}
	if top < 0 || bottom <= top {
		return nil, NewInvalidInput("冰芯深度区间无效：0 <= top < bottom（%v, %v）", top, bottom)
	}
	return &Core{
		Name:          name,
		Site:          site,
		TopDepthCM:    top,
		BottomDepthCM: bottom,
		Status:        CoreStatusRegistered,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

// DepthContains 判断给定深度是否位于冰芯范围内。
func (c *Core) DepthContains(depth float64) bool {
	return depth >= c.TopDepthCM && depth <= c.BottomDepthCM
}
