package dto

type GuideQueryDto struct {
	Origin string `form:"origin" binding:"omitempty,oneof=hcm hanoi other"`
	Lang   string `form:"lang" binding:"omitempty,oneof=vi en"`
}
