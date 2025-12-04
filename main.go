package main

import (
	"fmt"
	"log"
	"os"
	"math/rand"
)

type CHIP8 struct {
	RAM [4096]uint8
	V [16]uint8
	AR uint16
	ProgramCounter uint16
	Stack [16]uint16
	SP uint8
	Input [16]uint8
	Display [64*32]uint8
	DT uint8
	ST uint8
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
	c.DT = 0
	c.ST = 0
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

func (c *CHIP8) IsKeyPressed(keyIndex uint8) bool {
    if keyIndex > 0xF {
        return false 
    }
    
    return c.Input[keyIndex] != 0
}

func (c *CHIP8) ExecOPCode(opCode uint16){
	// NNN (Address) - 12 bits
    NNN := opCode & 0x0FFF 
    
    // NN (Constant) - 8 bits
    NN := uint8(opCode & 0x00FF) 
    
    // X and Y (Register indices) - 4 bits each
    X := uint8((opCode & 0x0F00) >> 8)
    Y := uint8((opCode & 0x00F0) >> 4)
    
    // N (Constant) - 4 bits
    N := uint8(opCode & 0x000F)

	switch opCode >> 12 {
	case 0x0:
		switch NN {
		case 0xE0:
			for i:=0; i< len(c.Display); i++ { c.Display[i] = 0 }
		case 0xEE:
			c.ProgramCounter = c.Stack[c.SP]
			c.SP--
		}
	case 0x1:
		c.ProgramCounter = NNN
	case 0x2:
		if c.SP > 15 {
			log.Fatal("Paic Stack over flow")
			return
		}
		c.Stack[c.SP] = c.ProgramCounter
		c.SP++
		c.ProgramCounter = NNN
	case 0x3:
		if c.V[X] == NN { c.ProgramCounter += 2}
	case 0x4:
		if c.V[X] != NN { c.ProgramCounter += 2}
	case 0x5:
		if c.V[X] == c.V[Y] { c.ProgramCounter += 2 }
	case 0x6:
		c.V[X] = NN
	case 0x7:
		c.V[X] += NN
	case 0x8:
		switch N {
		case 0:
			c.V[X] = c.V[Y]
		case 1:
			c.V[X] = c.V[X] | c.V[Y]
		case 2:
			c.V[X] = c.V[X] & c.V[Y]
		case 3:
			c.V[X] = c.V[X] ^ c.V[Y]
		case 4:
			sum := uint16(c.V[X]) + uint16(c.V[Y])
			if sum > 255 { c.V[0xF]=1 } else { c.V[0xF]=0 }
			c.V[X] = uint8(sum)
		case 5:
			if c.V[X]>c.V[Y] { c.V[0xF]=1 } else { c.V[0xF]=0 }
			c.V[X] = c.V[X] - c.V[Y]
		case 6:
			c.V[0xF] = c.V[X] & 0x1
			c.V[X] >>= 1
		case 7:
			if c.V[Y] >= c.V[X] { c.V[0xF] = 1 } else { c.V[0xF] = 0 }
			c.V[X] = c.V[Y] - c.V[X]
		case 0xE:
			c.V[0xF] = c.V[X] >> 7
			c.V[X] <<= 1
		}
	case 0x9:
		if c.V[X] != c.V[Y] { c.ProgramCounter += 2 }
	case 0xA:
		c.AR = NNN
	case 0xB:
		c.ProgramCounter = (NNN + uint16(c.V[0]))
	case 0xC:
		randByte := uint8(rand.Intn(256))
		c.V[X] = randByte & NN
	case 0xD:
		c.V[0xf] = 0 // Initial check is correct

		startX := uint16(c.V[X])
		startY := uint16(c.V[Y])

		for i := 0; i < int(N); i++ {
			// Using c.AR for the I register is correct, based on your case 0xA
			spriteByte := c.RAM[c.AR + uint16(i)] 
			screenY := (startY + uint16(i)) % 32
			
			for j := 0; j < 8; j++ {
				// 1. Check if the sprite bit is ON (1)
				if (spriteByte & (0x80 >> j)) != 0 { 
					
					screenX := (startX + uint16(j)) % 64
					pixelIndex := screenX + (screenY * 64)

					// 2. Collision Check (sets VF=1 if ON pixel turns OFF)
					if c.Display[pixelIndex] == 1 { 
						c.V[0xF] = 1 
					}

					// 3. XOR Draw: Flip the pixel state
					c.Display[pixelIndex] ^= 1 
				}
			}
		}
	case 0xE:
		switch NN{
		case 0x9E:
		if c.IsKeyPressed(c.V[X]) { 
            c.ProgramCounter += 2 
        }
		case 0xA1:
		if !c.IsKeyPressed(c.V[X]) { 
            c.ProgramCounter += 2 
        }}
	case 0xF:
		switch NN {
		case 0x07:
			c.V[X] = c.DT
		case 0x0A:
			keyPress := false

			// Check the state of all 16 keys (0x0 through 0xF)
			for i := uint8(0); i <= 0xF; i++ {
				if c.IsKeyPressed(i) {
					// Key found: Store key value in VX and stop searching
					c.V[X] = i
					keyPress = true
					break
				}
			}

			// If no key was pressed, we must redo this instruction in the next cycle.
			// We reverse the PC increment that happened in the Cycle() function.
			if !keyPress {
				c.ProgramCounter -= 2 
			}
		case 0x15:
			c.DT = c.V[X]
		case 0x18:
			c.ST = c.V[X]
		case 0x1E:
			c.AR += uint16(c.V[X])
		case 0x29:
			c.AR = uint16(c.V[X]) * 5
		case 0x33:
			value := c.V[X]
			c.RAM[c.AR]   = value / 100 
			c.RAM[c.AR+1] = (value / 10) % 10
			c.RAM[c.AR+2] = value % 10
		case 0x55:
			for i := uint16(0); i <= uint16(X); i++ {
				c.RAM[c.AR + i] = c.V[i]
			}
		case 0x65:
			for i := uint16(0); i <= uint16(X); i++ {
				c.V[i] = c.RAM[c.AR + i]
			}
		}
	}
}

func main() {
	var chip CHIP8
	chip.Initialize()

	err := chip.LoadROM("./pong.rom")
	if err != nil {
		log.Fatal(err)
	}

	chip.Cycle()
}



