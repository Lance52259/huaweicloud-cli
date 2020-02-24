package config

import "fmt"

const(
	StatementCn = "我们深知隐私对您的重要性，并会尊重和保护您的隐私。" +
		"使用本工具需要保存您的 AK SK、token等信息，方便您使用华为云产品提供认证。"+
		"我们保证收集的信息只保存与本地,不会用作其他用途。" +
		"在您使用本工具的过程中，我们建议您不要做违法的事情，"+
		"您的所作所为皆出自您的意愿，使用本工具产生的一切法律风险将由您个人承担。您是否同意？"

	StatementEn = "We understand the importance of privacy to you, and we respect and protect your privacy." +
		"if you decide to use this tool, We'll save your AK/SK, token, etc, so that you can use Huawei cloud products to provide authentication." +
		"We promise that the information we collect will only be stored locally and will never be used for other purposes." +
		"In the process of using this tool, we recommend that you do not do illegal things. All your actions are based on your wishes." +
		"All legal risks arising from using this tool will be borne by you. Do you agree?"
)

func ShowStatement() {
	fmt.Println(StatementEn)
	fmt.Print("agree input yes，disagree input no: ")
}