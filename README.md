# 华为云命令行工具
华为云命令行工具（Huawei Cloud CLI）是基于华为云OpenAPI建立的管理工具，软件安装完成之后软件的属主为当前用户。您可以通过此工具调用华为云OpenAPI来管理您的华为云产品。该工具提供的命令与华为云OpenAPI一一对应，灵活性高且易于扩展。

## 特性：
Huawei Cloud CLI基于GO-lang语言开发，以OpenAPI为元数据驱动命令解析与执行，最终以HTTPS协议与华为云OpenAPI交互，具备如下特性：
1.  采用单一可执行文件发布，绿色免安装，解压后即可使用
2.  支持多种操作系统，包括Linux、Windows、Mac
3.  易于扩展，您可基于该工具对华为云OpenAPI进行封装，扩展出您想要的功能

## 使用说明
命令行使用举例：

    $ hcloud --help                               //系统级帮助，列出使用帮助
    $ hcloud Anti-DDoS --help                     //列出Anti-DDoS服务可用api列表
    $ hcloud configure --help                     //配置功能帮助
    $ hcloud configure init                       //初始化配置项
    $ hcloud Anti-DDoS ListDDosStatus --help      //列出具体API接口参数信息
    $ hcloud Anti-DDoS ListDDosStatus --profile=default     //初始化配置项后调用api
    $ hcloud Anti-DDoS ListDDosStatus --region=xxx --access-key=xxx --secret-key=xxx   //未初始化配置项时调用api

更多帮助请使用--help查询，在线帮助文档请参考：https://support.huaweicloud.com/productdesc-hcli/hcli_01.html。

## 配置参数
按照华为云OpenAPI使用规范，为保证本工具的正常使用需要配置以下个人数据：
* 1、profile：配置列表的名称，工具支持多份配置数据，按配置列表的名称进行区分
* 2、mode：华为云支持token和AKSK两种认证模式，推荐使用AKSK。
* 3、access-key：访问密钥ID（AK），是您在华为云的长期身份凭证，您可以通过访问密钥对华为云API的请求进行签名。华为云通过AK识别访问用户的身份，通过SK对请求数据进行签名验证，用于确保请求的机密性、完整性和请求者身份的正确性（https://support.huaweicloud.com/intl/zh-cn/usermanual-ca/zh-cn_topic_0046606340.html）。
* 4、secret-key：秘密访问密钥（SK），是您在华为云的长期身份凭证。华为云通过AK识别访问用户的身份，通过SK对请求数据进行签名验证，用于确保请求的机密性、完整性和请求者身份的正确性（https://support.huaweicloud.com/intl/zh-cn/usermanual-ca/zh-cn_topic_0046606340.html）。
* 5、project-id：项目ID（https://support.huaweicloud.com/api-projectman/projectman_api_1005.html）。
* 6、region：所属区域（https://support.huaweicloud.com/iam_faq/iam_01_0011.html）。
* 7、security-token：用户获取的临时token，必须和临时AK/SK同时使用（https://support.huaweicloud.com/api-iam/iam_04_0002.html）。
* 8、X-Auth-Token：是系统颁发给IAM用户的访问令牌，承载用户的身份、权限等信息（https://support.huaweicloud.com/api-iam/iam_30_0000.html）。
* 9、domain-id：IAM用户所属账号ID（https://support.huaweicloud.com/api-iam/iam_17_0002.html）。

上述信息仅用于工具在OpenAPI调用时透传给华为云API网关，是进行接口鉴权的必要数据。您可通过configure命令将上述信息配置后加密保存在您计算机当前用户的家目录下的config.json文件中，默认永久保存除非用户使用configure命令删除或者直接对config.json文件清理。您也可以在调用API的命令行中直接输入相关配置而不进行本地保存。
存储位置举例：
* Linux系统: /home/{当前用户名}/.hcloud/config.json

* Windows系统：C:\Users\{当前用户名}\.hcloud\config.json

* Mac系统：/Users/{当前用户名}/.hcloud/config.json

## 日志参数
在使用本工具过程中产生的某些错误日志，会记录在日志文件中，默认日志级别为error，日志文件大小为20M，日志保留时间为90天。
您可通过以下参数来修改日志相关配置：
* 1、level：日志记录级别[info|warning|error]
* 2、max-file-num：日志文件保留个数
* 3、max-file-size：单个日志文件大小(M)
* 4、retention-period：日志文件保留时间(天)

日志存放位置：
* Linux系统: /home/{当前用户名}/.hcloud/log

* Windows系统：C:\Users\{当前用户名}\.hcloud\log

* Mac系统：/Users/{当前用户名}/.hcloud/log

## 用户指南
*   [用户指南](https://support.huaweicloud.com/productdesc-hcli/hcli_01.html)