package main

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
)

var palette = []color.Color{
	color.RGBA{0, 0, 0, 255},       // 0: Preto (Fundo)
	color.RGBA{85, 85, 85, 255},    // 1: Cinza Escuro
	color.RGBA{170, 170, 170, 255}, // 2: Cinza Claro
	color.RGBA{255, 255, 255, 255}, // 3: Branco
}

func DecodeCHR(filename, output string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}

	// Calcula as dimensões
	tileCount := int(stat.Size() / int64(TileSize))
	if tileCount == 0 {
		return fmt.Errorf("arquivo está vazio ou é muito pequeno")
	}

	imgWidth := TilesPerRow * PixelsPerTile
	rows := (tileCount + TilesPerRow - 1) / TilesPerRow
	imgHeight := rows * PixelsPerTile

	// Usa uma imagem paletizada para eficiência e precisão
	img := image.NewPaletted(image.Rect(0, 0, imgWidth, imgHeight), palette)

	buf := make([]byte, TileSize)
	reader := bufio.NewReader(file)

	tileIndex := 0
	for {
		// Lê 16 bytes (um tile)
		bytesRead, err := io.ReadFull(reader, buf)
		if err == io.EOF {
			break
		}
		if err != nil && err != io.ErrUnexpectedEOF {
			return err
		}
		// Trata leituras parciais (preenchimento no fim do arquivo)
		if bytesRead < TileSize {
			for i := bytesRead; i < TileSize; i++ {
				buf[i] = 0
			}
		}

		// Calcula a posição do tile
		tileX := (tileIndex % TilesPerRow) * PixelsPerTile
		tileY := (tileIndex / TilesPerRow) * PixelsPerTile

		// Decodifica os 16 bytes em pixels 8x8
		for y := 0; y < 8; y++ {
			plane0 := buf[y]
			plane1 := buf[y+8]

			for x := 0; x < 8; x++ {
				// Extrai os bits: o bit alto é do plano 1, o bit baixo é do plano 0
				// Os bits são armazenados do MSB (esquerda) para o LSB (direita)
				shift := 7 - x
				bit0 := (plane0 >> shift) & 1
				bit1 := (plane1 >> shift) & 1
				colorIdx := (bit1 << 1) | bit0

				img.SetColorIndex(tileX+x, tileY+y, colorIdx)
			}
		}

		tileIndex++
		if bytesRead < TileSize {
			break
		}
	}

	// Salva o PNG
	outFile, err := os.Create(output)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, img)
}

func EncodeCHR(filename, output string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Decodifica a imagem (suporta png, jpg, etc.)
	srcImg, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	bounds := srcImg.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	// Converte para RGBA para uma leitura de pixels consistente
	rgbaImg := image.NewRGBA(bounds)
	draw.Draw(rgbaImg, bounds, srcImg, bounds.Min, draw.Src)

	outFile, err := os.Create(output)
	if err != nil {
		return err
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)

	// Itera pela imagem em blocos 8x8
	for ty := 0; ty < height; ty += 8 {
		for tx := 0; tx < width; tx += 8 {

			// Prepara os 16 bytes para este tile (Plano 0 e Plano 1)
			var plane0 [8]byte
			var plane1 [8]byte

			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					// Verificação de segurança para imagens não divisíveis por 8
					if tx+x >= width || ty+y >= height {
						continue
					}

					// Obtém a cor do pixel
					c := rgbaImg.RGBAAt(tx+x, ty+y)

					// Quantiza a cor para o índice 0-3 baseado na Luminância
					// Isso corrige o erro onde cores não exatas causavam pixels pretos
					idx := colorToIndex(c)

					if (idx & 1) != 0 {
						plane0[y] |= (1 << (7 - x))
					}
					if (idx & 2) != 0 {
						plane1[y] |= (1 << (7 - x))
					}
				}
			}

			// Escreve o Plano 0
			if _, err := writer.Write(plane0[:]); err != nil {
				return err
			}
			// Escreve o Plano 1
			if _, err := writer.Write(plane1[:]); err != nil {
				return err
			}
		}
	}

	return writer.Flush()
}

// colorToIndex mapeia qualquer cor para a paleta de 2 bits do NES (0-3)
// usando o cálculo padrão de luminância.
func colorToIndex(c color.RGBA) byte {
	// Se for totalmente transparente, retorna 0
	if c.A == 0 {
		return 0
	}

	// Calcula a Luminância: Y = 0.299R + 0.587G + 0.114B
	// Usamos aritmética de inteiros para maior velocidade
	lum := (uint32(c.R)*299 + uint32(c.G)*587 + uint32(c.B)*114) / 1000

	// Mapeia a luminância (0-255) para o índice de 2 bits (0-3)
	// Limiares: <64=0, <128=1, <192=2, caso contrário 3
	if lum < 64 {
		return 0 // Preto
	} else if lum < 128 {
		return 1 // Cinza Escuro
	} else if lum < 192 {
		return 2 // Cinza Claro
	}
	return 3 // Branco
}
