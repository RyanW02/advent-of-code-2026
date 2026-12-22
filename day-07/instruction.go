package challenge

import "fmt"

type Instruction interface {
	Entity() string
}

type AbsoluteInstruction struct {
	entity string
	X      int
	Y      int
}

var _ Instruction = (*AbsoluteInstruction)(nil)

func NewAbsoluteInstruction(entity string, x int, y int) AbsoluteInstruction {
	return AbsoluteInstruction{
		entity: entity,
		X:      x,
		Y:      y,
	}
}

func (i AbsoluteInstruction) Entity() string {
	return i.entity
}

func (i AbsoluteInstruction) String() string {
	return fmt.Sprintf("%s is at %d,%d", i.entity, i.X, i.Y)
}

type RelativeInstruction struct {
	entity         string
	RelativeEntity string
	OffsetX        int
	OffsetY        int
}

var _ Instruction = (*RelativeInstruction)(nil)

func NewRelativeInstruction(entity, relativeEntity string, offsetX int, offsetY int) RelativeInstruction {
	return RelativeInstruction{
		entity:         entity,
		RelativeEntity: relativeEntity,
		OffsetX:        offsetX,
		OffsetY:        offsetY,
	}
}

func (i RelativeInstruction) Entity() string {
	return i.entity
}

func (i RelativeInstruction) String() string {
	return fmt.Sprintf("%s is %d,%d from %s", i.entity, i.OffsetX, i.OffsetY, i.RelativeEntity)
}

type BetweenInstruction struct {
	entity       string
	FirstEntity  string
	SecondEntity string
}

var _ Instruction = (*BetweenInstruction)(nil)

func NewBetweenInstruction(entity string, firstEntity string, secondEntity string) BetweenInstruction {
	return BetweenInstruction{
		entity:       entity,
		FirstEntity:  firstEntity,
		SecondEntity: secondEntity,
	}
}

func (i BetweenInstruction) Entity() string {
	return i.entity
}

func (i BetweenInstruction) String() string {
	return fmt.Sprintf("%s is between %s and %s", i.entity, i.FirstEntity, i.SecondEntity)
}
