// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"hwcloudcli/util"
	"io"
	"strings"
)

// 被解析的字符的类型
type runeType int

// 记录解析过程中的状态
type parserState int

// 当前被处理的字符的分类
const (
	unknownRuneType     runeType = iota // 类型未知
	spaceRuneType                       // 空格
	doubleQuoteRuneType                 // 双引号中（支持转义）的字符
	singleQuoteRuneType                 // 单引号中（不支持转义）的字符
	escapeRuneType                      // 转义字符
	eofRuneType                         // 结束符
)

// 解析器当前状态
const (
	startState          parserState = iota // 还未开始处理当前字符串
	inWordState                            // 处理到词语的一部分
	escapingState                          // 已处理一个转义符，下一个是文字类的字符
	escapingQuotedState                    // 已处理一个引号后的转义字符
	doubleQuotingState                     // 处理双引号中（支持转义）的字符串
	singleQuotingState                     // 处理单引号中（不支持转义）的字符串
)

// 保存字符与其字符类型的映射信息
type runeTypeMapper map[rune]runeType

// 将入参转为一个被分类的字符队列，忽略空格和注释内容
type runeParser inputParser

// 将入参字符串转为一个被分类的字符队列
type inputParser struct {
	input      bufio.Reader
	typeMapper runeTypeMapper
}

// 创建一个解析器
func NewParser(r io.Reader) *inputParser {
	return getParser(r)
}

// 返回下一个单词，若已完成解析，返回io.EOF
func (ip *inputParser) Next() (string, error) {
	for {
		return ip.scanInputStream()
	}
}

// 创建入参字符串解析器
func getParser(r io.Reader) *inputParser {
	return &inputParser{input: *(bufio.NewReader(r)), typeMapper: buildRuneTypeMapper()}
}

type processProcessor struct {
	currentState parserState
	currentByte  bytes.Buffer
}

// 从入参字符串中扫描出各个词语
func (ip *inputParser) scanInputStream() (string, error) {
	var nextRune rune
	var nextRuneType runeType
	var err error
	pp := &processProcessor{currentState: startState, currentByte: bytes.Buffer{}}
	for {
		nextRune, _, err = ip.input.ReadRune()
		nextRuneType = ip.typeMapper.getRuneType(nextRune)
		if err == io.EOF {
			nextRuneType = eofRuneType
			err = nil
		} else if err != nil {
			return util.NullString, err
		}

		switch pp.currentState {
		case startState:
			// 处理初始状态
			if err = pp.processStartStat(nextRuneType, nextRune); err != nil {
				return util.NullString, err
			}
		case inWordState:
			// 处理解析到一半的词语
			if pp.processInWordState(nextRuneType, nextRune) {
				return buildWord(*pp), nil
			}
		case escapingState:
			// 处理转义符后的字符
			if err = pp.processEscapingState(nextRuneType, nextRune); err != nil {
				return util.NullString, err
			}
		case escapingQuotedState:
			// 处理在双引号中,转义符后的字符
			if err = pp.processEscapingQuotedState(nextRuneType, nextRune); err != nil {
				return util.NullString, err
			}
		case doubleQuotingState:
			// 处理在双引号中(支持转义)的内容
			if err = pp.processDoubleQuotingState(nextRuneType, nextRune); err != nil {
				return util.NullString, err
			}
		case singleQuotingState:
			// 处理在单引号中(不支持转义)的内容
			if err = pp.processSingleQuotingState(nextRuneType, nextRune); err != nil {
				return util.NullString, err
			}
		default:
			return util.NullString, fmt.Errorf("Unexpected state: %v", pp.currentState)
		}
	}
}

// 处理初始状态,若一开始即扫描到结束符,则返回io.EOF
func (pp *processProcessor) processStartStat(nextRuneType runeType, nextRune rune) error {
	switch nextRuneType {
	case eofRuneType:
		return io.EOF
	case spaceRuneType:
		// 忽略初始的空格
		return nil
	case doubleQuoteRuneType:
		pp.currentState = doubleQuotingState
		return nil
	case singleQuoteRuneType:
		pp.currentState = singleQuotingState
		return nil
	case escapeRuneType:
		pp.currentState = escapingState
		return nil
	default:
		pp.currentState = inWordState
		pp.currentByte.WriteRune(nextRune)
		return nil
	}
}

// 处理解析到一半的词语,返回值标识当前词语是否处理完成
func (pp *processProcessor) processInWordState(nextRuneType runeType, nextRune rune) bool {
	switch nextRuneType {
	case eofRuneType, spaceRuneType:
		return true
	case doubleQuoteRuneType:
		pp.currentState = doubleQuotingState
		return false
	case singleQuoteRuneType:
		pp.currentState = singleQuotingState
		return false
	case escapeRuneType:
		pp.currentState = escapingState
		return false
	default:
		pp.currentByte.WriteRune(nextRune)
		return false
	}
}

// 处理转义符后的字符.转义符的下一个字符不允许是结束符
func (pp *processProcessor) processEscapingState(nextRuneType runeType, nextRune rune) error {
	switch nextRuneType {
	case eofRuneType:
		return errors.New("EOF found after escape character")
	default:
		pp.currentState = inWordState
		pp.currentByte.WriteRune(nextRune)
		return nil
	}
}

// 处理在双引号中,转义符后的字符.转义符的下一个字符不允许是结束符
func (pp *processProcessor) processEscapingQuotedState(nextRuneType runeType, nextRune rune) error {
	switch nextRuneType {
	case eofRuneType:
		return errors.New("EOF found after escape character")
	default:
		pp.currentState = doubleQuotingState
		pp.currentByte.WriteRune(nextRune)
		return nil
	}
}

// 处理在双引号中(支持转义)的内容.前半个双引号的下一个字符不允许是结束符
func (pp *processProcessor) processDoubleQuotingState(nextRuneType runeType, nextRune rune) error {
	switch nextRuneType {
	case eofRuneType:
		return errors.New("EOF found when expecting closing quote")
	case doubleQuoteRuneType:
		pp.currentState = inWordState
		return nil
	case escapeRuneType:
		pp.currentState = escapingQuotedState
		return nil
	default:
		pp.currentByte.WriteRune(nextRune)
		return nil
	}
}

// 处理在单引号中(不支持转义)的内容.前半个单引号的下一个字符不允许是结束符
func (pp *processProcessor) processSingleQuotingState(nextRuneType runeType, nextRune rune) error {
	switch nextRuneType {
	case eofRuneType:
		return errors.New("EOF found when expecting closing quote")
	case singleQuoteRuneType:
		pp.currentState = inWordState
		return nil
	default:
		pp.currentByte.WriteRune(nextRune)
		return nil
	}
}

// 将入参字符串切分,便于后续处理.处理过程中会去除参数的转义、引号及多余的空格
func splitInteractiveInput(s string) ([]string, error) {
	l := NewParser(strings.NewReader(s))
	subStrings := make([]string, 0)
	for {
		word, err := l.Next()
		if err != nil {
			if err == io.EOF {
				return subStrings, nil
			}
			return subStrings, err
		}
		subStrings = append(subStrings, word)
	}
}

// 构造当前词组
func buildWord(pp processProcessor) string {
	return pp.currentByte.String()
}

// 将字符与其类别写入map，便于入参字符串的解析时匹配
func (rtm runeTypeMapper) addRuneType(runes string, tokenType runeType) {
	for _, runeChar := range runes {
		rtm[runeChar] = tokenType
	}
}

// 获取当前字符的类别
func (rtm runeTypeMapper) getRuneType(runeVal rune) runeType {
	tp, ok := rtm[runeVal]
	if ok {
		return tp
	} else {
		return unknownRuneType
	}
}

// 初始化(空格，引号，转义符，注释符)的分类信息，便于入参字符串被逐个解析
func buildRuneTypeMapper() runeTypeMapper {
	rc := runeTypeMapper{}
	rc.addRuneType(" \t\r\n", spaceRuneType)
	rc.addRuneType(`"`, doubleQuoteRuneType)
	rc.addRuneType("'", singleQuoteRuneType)
	rc.addRuneType(`\`, escapeRuneType)
	return rc
}
