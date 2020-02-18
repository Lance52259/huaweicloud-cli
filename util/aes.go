package util

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

type AES_MODE string

const (
	CBC AES_MODE = "cbc"
	GCM AES_MODE = "gcm"
	CryptKey     = "8u2w2v1l2g2n4e0f8u2w2v1l2g2n4e0f"
	Nonce        = "8u2w2v1l2g2n"
)

/*
  CBC模式+PKCS7
*/

/* 加密： 填充明文， 长度为分组长度的整数倍，填充内容为需要填充数据的大小 */
func PKCS7Padding(plainText []byte, blockSize int) []byte {
	paddingSize := blockSize - len(plainText) % blockSize
	paddingData := bytes.Repeat([]byte{byte(paddingSize)}, paddingSize)
	return append(plainText, paddingData...)
}

/* 解密： 去除填充 */
func PKCS7UnPadding(paddingData []byte) []byte {
	dataLength := len(paddingData)
	paddingSize := int(paddingData[dataLength-1])
	return paddingData[:(dataLength - paddingSize)]
}

/* 加密过程，传入明文和秘钥 */
func AesCbcEncrypt(plainText, key []byte) ([]byte, error) {

	if 0 == len(plainText) {
		return nil, fmt.Errorf("empty plainText")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	paddingText := PKCS7Padding(plainText, blockSize)
	blockMode := cipher.NewCBCEncrypter(block, key[:blockSize])
	cryptData := make([]byte, len(paddingText))
	blockMode.CryptBlocks(cryptData, paddingText)
	return cryptData, nil
}

/* 解密过程，传入密文和秘钥 */
func AesCbcDecrypt(cryptData, key []byte) ([]byte, error) {

	if 0 == len(cryptData) {
		return nil, fmt.Errorf("empty cryptData")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	blockMode := cipher.NewCBCDecrypter(block, key[:blockSize])
	paddingText := make([]byte, len(cryptData))
	blockMode.CryptBlocks(paddingText, cryptData)
	plainText := PKCS7UnPadding(paddingText)
	return plainText, nil
}

func AesGcmEncrypt(plainText, key, nonce []byte) ([]byte, error) {

	if 0 == len(plainText) {
		return nil, fmt.Errorf("empty plainText")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcmAsm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	cryptData := gcmAsm.Seal(nil, nonce, plainText, nil)

	return cryptData, nil
}

func AesGcmDecrypt(cryptData, key, nonce []byte) ([]byte, error) {

	if 0 == len(cryptData) {
		return nil, fmt.Errorf("empty cryptData")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcmAsm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	plainText, err := gcmAsm.Open(nil, nonce, cryptData, nil)
	if err != nil {
		return nil, err
	}

	return plainText, nil
}

func AesEncrypt(plainText []byte, mode AES_MODE) ([]byte, error){

	switch mode{
	case CBC:
		return AesCbcEncrypt(plainText, []byte(CryptKey))
	case GCM:
		return AesGcmEncrypt(plainText, []byte(CryptKey), []byte(Nonce))
	default:
		return plainText, nil
	}
}

func AesDecrypt(cryptData []byte, mode AES_MODE) ([]byte, error){
	switch mode{
	case CBC:
		return AesCbcDecrypt(cryptData, []byte(CryptKey))
	case GCM:
		return AesGcmDecrypt(cryptData, []byte(CryptKey), []byte(Nonce))
	default:
		return cryptData, nil
	}
}