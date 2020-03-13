# 华为云 CLI
华为云命令行工具 CLI（Huawei Cloud CLI）是基于华为云开放 API 建立的管理工具。借助此工具，您可以通过调用华为云开放 API 来管理华为云产品。该命令行工具与华为云开放 API 一一对应，灵活性高且易于扩展。

## 特性：
HCloud CLI 命令行工具， 基于 GO-lang 开发， 基于元数据驱动+引擎， 采用 YAML、JSON、Handlebar 等， 具备如下特性：
1.  单一可执行文件， 绿色安装， 随便拷贝安装
2.  多操作系统支持， 包括 Linux、Windows、Mac 等
3.  可扩展。 您可基于该命令行工具对华为云原生 API 进行封装，扩展出您想要的功能

## 使用帮助
*   hcloud --help                             //系统级帮助，列出使用帮助
*   hcloud ecs --help                         //列出ecs服务可用api列表
*   hcloud configure help                     //配置功能帮助
*   hcloud ecs NovaListServers --help         //列出具体API接口参数信息
*   hcloud vpc ListVpcs --profile=default     //配置AK/SK或者token后调用api
*   hcloud vpc ListVpcs --region=br-iaas-odin1 --project_id=xxx --access-key=xxx --secret-key=xxx //不配置AK/SK或者token时调用api
*   hcloud update                             //升级软件
*   hcloud version                            //查看软件版本
*   hcloud configure init                     //创建配置数据
*   hcloud configure list                     //查看配置信息
*   hcloud configure delete --profile=default //删除配置信息
更多帮助请使用--help查询

## configure命令参数说明
按照华为云OpenAPI使用规范，本工具在OpenAPI的认证鉴权时采用AK/SK或Token的方式进行。当你基于配置进行api调用时以下个人信息需要配置到配置文件config.json中
* 1、profile：配置文件标记，工具支持多份配置数据
* 2、mode：华为云支持token和AK/SK两种认证模式，默认推荐使用AK/SK。
* 3、access-key：访问密钥ID（AK）
* 4、secret-key：对应访问密钥ID的秘密访问密钥
* 5、project：项目ID
* 6、region：所属区域
* 7、stsToken：securitytoken用户获取的临时token必须和临时AK/SK同时使用
* 8、X-Auth-Token：用户通过账号密码获取的自身的token

更加全面和详细的在线帮助文档正在建设中，敬请期待。
