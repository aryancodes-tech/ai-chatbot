package tools

import (
	"encoding/json"
	"errors"
	"log"
	"strconv"

	constants "01-basic-api-calling/contants"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

// calculatorArgs is the JSON the model sends to the calculator.
type calculatorArgs struct {
	// Expression is the arithmetic expression to evaluate.
	Expression string `json:"expression"`
}

// expressionParser reads one arithmetic expression from left to right.
type expressionParser struct {
	// expression is the full input.
	expression string
	// pos is the next byte index to read.
	pos int
}

// calculatorTool is the function tool the model uses for arithmetic.
func calculatorTool() responses.ToolUnionParam {
	return responses.ToolUnionParam{
		OfFunction: &responses.FunctionToolParam{
			Name:        constants.CalculatorToolName,
			Description: openai.String(constants.CalculatorToolDescription),
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					constants.CalculatorExpressionParam: map[string]any{
						"type":        "string",
						"description": constants.CalculatorExpressionDescription,
					},
				},
				"required":             []string{constants.CalculatorExpressionParam},
				"additionalProperties": false,
			},
		},
	}
}

// runCalculator evaluates the calculator arguments and returns the text to send back to the model.
func runCalculator(arguments string) string {
	var args calculatorArgs
	if err := json.Unmarshal([]byte(arguments), &args); err != nil || len(args.Expression) == 0 {
		return constants.CalculatorInvalidExpressionMessage
	}

	value, err := evaluate(args.Expression)
	if err != nil {
		return err.Error()
	}

	result := strconv.FormatFloat(value, 'g', 12, 64)
	log.Println("Calculator Log: ", args.Expression, result)
	return result
}

// evaluate returns the value of expression.
func evaluate(expression string) (float64, error) {
	if len(expression) == 0 {
		return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
	}

	parser := &expressionParser{expression: expression}
	value, err := parser.parseExpression()
	if err != nil {
		return 0, err
	}

	parser.skipSpace()
	if parser.pos != len(parser.expression) {
		return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
	}

	return value, nil
}

// parseExpression reads a sum or difference of terms.
func (p *expressionParser) parseExpression() (float64, error) {
	value, err := p.parseTerm()
	if err != nil {
		return 0, err
	}

	for {
		p.skipSpace()
		if p.pos >= len(p.expression) {
			return value, nil
		}

		operator := p.expression[p.pos]
		if operator != '+' && operator != '-' {
			return value, nil
		}
		p.pos++

		next, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if operator == '+' {
			value += next
			continue
		}
		value -= next
	}
}

// parseTerm reads a product or quotient of unary values.
func (p *expressionParser) parseTerm() (float64, error) {
	value, err := p.parseUnary()
	if err != nil {
		return 0, err
	}

	for {
		p.skipSpace()
		if p.pos >= len(p.expression) {
			return value, nil
		}

		operator := p.expression[p.pos]
		if operator != '*' && operator != '/' {
			return value, nil
		}
		p.pos++

		next, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if operator == '*' {
			value *= next
			continue
		}
		if next == 0 {
			return 0, errors.New(constants.CalculatorDivisionByZeroMessage)
		}
		value /= next
	}
}

// parseUnary reads an optional leading sign and then a primary value.
func (p *expressionParser) parseUnary() (float64, error) {
	p.skipSpace()
	if p.pos >= len(p.expression) {
		return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
	}

	if p.expression[p.pos] == '-' {
		p.pos++
		value, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		return -value, nil
	}
	if p.expression[p.pos] == '+' {
		p.pos++
		return p.parseUnary()
	}

	return p.parsePrimary()
}

// parsePrimary reads a parenthesized expression or a number.
func (p *expressionParser) parsePrimary() (float64, error) {
	p.skipSpace()
	if p.pos >= len(p.expression) {
		return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
	}

	if p.expression[p.pos] == '(' {
		p.pos++
		value, err := p.parseExpression()
		if err != nil {
			return 0, err
		}
		p.skipSpace()
		if p.pos >= len(p.expression) || p.expression[p.pos] != ')' {
			return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
		}
		p.pos++
		return value, nil
	}

	return p.parseNumber()
}

// parseNumber reads a decimal number.
func (p *expressionParser) parseNumber() (float64, error) {
	p.skipSpace()
	start := p.pos
	sawDigit := false
	sawDot := false

	for p.pos < len(p.expression) {
		ch := p.expression[p.pos]
		if ch >= '0' && ch <= '9' {
			sawDigit = true
			p.pos++
			continue
		}
		if ch == '.' && !sawDot {
			sawDot = true
			p.pos++
			continue
		}
		break
	}

	if !sawDigit {
		return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
	}

	value, err := strconv.ParseFloat(p.expression[start:p.pos], 64)
	if err != nil {
		return 0, errors.New(constants.CalculatorInvalidExpressionMessage)
	}

	return value, nil
}

// skipSpace moves past spaces and tabs.
func (p *expressionParser) skipSpace() {
	for p.pos < len(p.expression) {
		ch := p.expression[p.pos]
		if ch != ' ' && ch != '\t' {
			return
		}
		p.pos++
	}
}
