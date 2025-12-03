package main

import (
	"fmt"
	"log"
	"os"
)

type CHIP8 struct {
	RAM [4096]uint8
	VRegisters [16]uint8
	AddressRegister uint16
	ProgramCounter uint16
	Stack [16]uint16
	StackPointer uint8
	Input [16]uint8
	Display [64*32]uint8
	DelayTimer uint8
	SoundTimer uint8
}

var fontSet = [80]uint8{
	0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
	0x20, 0x60, 0x20, 0x20, 0x70, // 1
	0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
	0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
	0x90, 0x90, 0xF0, 0x10, 0x10, // 4
	0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
	0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
	0xF0, 0x10, 0x20, 0x40, 0x40, // 7
	0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
	0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
	0xF0, 0x90, 0xF0, 0x90, 0x90, // A
	0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
	0xF0, 0x80, 0x80, 0x80, 0xF0, // C
	0xE0, 0x90, 0x90, 0x90, 0xE0, // D
	0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
	0xF0, 0x80, 0xF0, 0x80, 0x80, // F
}

func (c *CHIP8) Initialize() {
	c.ProgramCounter = 0x200

	for i := 0; i < 80; i++ {
		c.RAM[0x50+i] = fontSet[i]
	}
	c.DelayTimer = 0
	c.SoundTimer = 0
}

func (c *CHIP8) LoadROM(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	if len(data) > 3584 {
		return fmt.Errorf("File too big: %d bytes", len(data))
	}

	copy(c.RAM[512:], data)
	return nil
}

func (c *CHIP8) Cycle() {
	f := uint16(c.RAM[c.ProgramCounter])
	s := uint16(c.RAM[c.ProgramCounter +1])
	opCode := f << 8 | s
	fmt.Printf("Ececuting OpCode: %X\n", opCode)

	c.ProgramCounter += 2

	c.ExecOPCode(opCode)

}

func (c *CHIP8) ExecOPCode(code uint16){}

func main() {
	var chip CHIP8
	chip.Initialize()

	err := chip.LoadROM("./pong.rom")
	if err != nil {
		log.Fatal(err)
	}

	chip.Cycle()
}



