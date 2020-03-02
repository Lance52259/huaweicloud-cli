package config

import "fmt"

const(
	StatementCn = "华为云命令行工具使用声明\n" +
		"\n"+
		"本工具采用命令行形式调用华为云OpenAPI（基于HTTPS/TLS1.3？协议），可实现对华为云产品的管理，支持对华为云所有OpenAPI的调用。按照华为云OpenAPI使用规范，" +
		"本工具在OpenAPI的认证鉴权时采用AK/SK或Token的方式进行，在访问某些资源的时候需要使用项目ID和区域。因此，为保证本工具的正常使用，需要涉及以下个人信息：\n" +
		"1、AK/SK、Token：用于完成在调用API时的认证鉴权；\n"+
		"2、项目ID、区域：用于指明要访问的资源。\n"+
		"您可以在每次执行命令时输入相关的AK/SK或Token、项目ID、区域，也可以通过configure命令将AK/SK或Token、项目ID、区域加密存储在您计算机本地从而避免在每次执行命令时输入它们，" +
		"当然，您也可以通过configure delete命令将之前加密保存的AK/SK或Token、项目ID、区域进行永久删除，这完全取决于您个人的意愿。\n"+
		"对于您提供的上述信息，本工具不进行对外共享、转让、公开披露。\n"+
		"根据适用的法律法规，您可能有访问、更改、删除、拒绝、限制或移植您上述信息的权利。对于您权利的行使，请通过本工具的帮助命令（help）查看相关命令或者通过文末的方式联系我们。\n"+
		"上述所有信息均存储于中华人民共和国境内。\n"+
		"您应确保，您使用本工具符合法律法规的要求。华为云仅按照您的指示，为您提供标准工具，并不对您使用本工具的合法合规性负责。\n"+
		"您理解上述信息均是为您提供服务之必需。如您不提供，将导致您无法正常使用我们的工具，我们将无法为您服务。\n"+
		"如您有任何疑问，可通过华为云隐私政策声明中的联系方式联系我们。如您想了解华为云更详细的隐私保护信息，请参考https://www.huaweicloud.com/declaration/sa_prp.html"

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