package tests

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"

	calculator "github.com/AlexeyGribchenko/calc-test"
)

var (
	calc      *calculator.Calculator
	lastError error
)

func InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		calc = calculator.NewCalculator()
		lastError = nil
		return ctx, nil
	})

	ctx.Step(`^у меня есть калькулятор$`, iHaveACalculator)
	ctx.Step(`^я ввожу число (\d+)$`, iEnterNumber)
	ctx.Step(`^я нажимаю кнопку "([^"]*)"$`, iPressButton)
	ctx.Step(`^результат должен быть (\d+)$`, resultShouldBe)
	ctx.Step(`^появляется ошибка "([^"]*)"$`, errorShouldAppear)
}

func iHaveACalculator() error {
	if calc == nil {
		return errors.New("калькулятор не создан")
	}
	return nil
}

func iEnterNumber(num int) error {
	calc.EnterNumber(float64(num))
	return nil
}

func iPressButton(button string) error {
	lastError = calc.PerformOperation(button)
	return nil
}

func resultShouldBe(expected int) error {
	if lastError != nil {
		return fmt.Errorf("ожидался результат, но получена ошибка: %v", lastError)
	}

	actual := calc.GetResult()
	if actual != float64(expected) {
		return fmt.Errorf("ожидалось %d, получено %f", expected, actual)
	}
	return nil
}

func errorShouldAppear(expectedErr string) error {
	if lastError == nil {
		return errors.New("ожидалась ошибка, но её не было")
	}

	if lastError.Error() != expectedErr {
		return fmt.Errorf("ожидалась ошибка '%s', получена '%s'", expectedErr, lastError.Error())
	}
	return nil
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		Name:                "Calculator Features",
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../features"},
			TestingT: t,
			Output:   colors.Colored(os.Stdout),
			Strict:   true,
		},
	}

	if status := suite.Run(); status != 0 {
		t.Fatalf("неудачный запуск feature-тестов, статус: %d", status)
	}
}
