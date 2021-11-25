# 华为云CLI（Huawei Cloud CLI，简称HCloud CLI）使用说明

## 简介
华为云CLI（Huawei Cloud CLI，简称HCloud CLI）提供丰富的产品和API集成能力，支持已上线华为云产品和API，与API一致的命令名和参数格式，支持自动升级保持与云服务开放API同步。

华为云CLI提供了以下系统级命令: [使用华为云命令行](#使用华为云命令行)、[自动补全](#自动补全)、[交互式提示](#交互式提示)、[配置管理](#配置管理)、[查询CLI版本](#查询CLI版本)、[CLI版本更新](#CLI版本更新)、[缓存清理](#缓存清理)、[CLI日志管理](#CLI日志管理)、[CLI模板管理](#CLI模板管理)、[帮助命令](#帮助命令)，另附[华为云命令行支持的选项](#华为云命令行支持的选项)，[无配置使用方式](#无配置使用)。下面将分别介绍。

## 使用华为云命令行

### 华为云命令格式如下：

    API调用命令格式如下：
    hcloud [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2 ...]
    命令说明：
    service对应产品短名，如ECS、IAM等；
    operation对应产品API，与API名称一致，如CreateServers；
    param对应请求Headers、Params、Body等中的参数，复杂结构采用“.”连接，数组采用server.n.id表示，如--server.1.id=1 --server.2.id=2，与API参数名一一对应；
    
    系统命令格式如下：
    hcloud [options] <systemCommand> <operation> [--param1=paramValue1 --param2=paramValue2 ...]

例如：

    示例1.1：
    $ hcloud vpc ListVpcs --cli-access-key=****** --cli-secret-key=****** --cli-region=cn-north-4
    {
        "vpcs": [
            {
                "id": "007eecda********bf99-24910aacaa89",
                "name": "Vpc_test97****389",
                "description": "this is test",
                "cidr": null,
                "status": "OK",
                "routes": [],
                "enterprise_project_id": "0"
            },
            {
                "id": "007eecda********bf99-24910aacaa89",
                "name": "Vpc_test97****389",
                "description": "this is test",
                "cidr": null,
                "status": "OK",
                "routes": [],
                "enterprise_project_id": "0"
            },
            ......
        ]
    }

### 认证信息配置        
华为云命令行工具支持 配置文件方式 和 命令行参数方式 传递鉴权信息：

1、配置文件方式

初次使用华为云命令行工具需要进行初始化，配置默认的信息，例如AK/SK 、常用region、默认输出格式等。

华为云命令行默认采用AK/SK的认证方式，AK和SK必须输入。用户可登录华为云[获取AK/SK](https://support.huaweicloud.com/iam_faq/iam_01_0618.html)。
详见[示例2.1](#示例2.1)。
    
2、命令行参数方式

华为云命令行除了可以使用配置文件进行openAPI的远程调用之外，同时也提供了无配置的操作方式，用户可以通过AK/SK或者用户名密码的方式直接进行openAPI的远程调用。

[如何获取domain_name、project_name和project_id ?](https://support.huaweicloud.com/devg-sdk/sdk_05_0003.html)

AK/SK方式 用户可以直接输入 ak/sk 进行华为云服务API的远程调用：

    示例1.2：
    $ hcloud dcs ListAvailableZones --cli-region=cn-north-4 --cli-access-key=****** --cli-secret-key=******

用户名密码方式 用户可以直接输入 IAM 用户名、密码、域账号、项目id：

    示例1.3：
    $ hcloud dcs ListAvailableZones --cli-region=cn-north-4 --cli-username=****** --cli-password=****** --cli-domain=****** --cli-project-id=06057682********4588f135

注： 其中项目id是非必选的，如果调用的华为云服务API可以不指定项目id，则用户可以省略 --project-id 参数。

## 自动补全

1、自动补全的控制，目前支持bash自动补全

  自动补全开启：
    
    示例1.4：
     $ hcloud  auto-complete on
     
  自动补全关闭：
  
     示例1.5：
     $ hcloud  auto-complete off
    
2、自动补全使用示例  
   
  命令自动补全华为云支持的configure级命令：
 
    示例1.6：
     $ hcloud conf
        hcloud configure 
                 
  命令自动补全华为云支持的服务级命令：
    
    示例1.7：
     $ hcloud e
       ecs  eip  elb  eps  evs

  命令自动补全华为云支持的接口级命令： 
 
    示例1.8：
     $ hcloud obs Get
     你可能是需要使用如下operation:
     
       GetAllMyBucket  GetObject     
     
     运行`hcloud OBS <operation> --help`获取更多的关于operation的使用帮助
    
  命令自动补全华为云支持的参数级命令：
 
    示例1.9：
    $ hcloud iam KeystoneUpdateMapping --
      --id                                           --mapping.rules.[N].remote.[N].any_one_of.[N]  --mapping.rules.[N].remote.[N].type            
      --mapping.rules.[N].local.[N].{*}.name         --mapping.rules.[N].remote.[N].not_any_of.[N]  --region 

## 交互式提示
华为云CLI支持功能强大的交互式提示，方便通过CLI构建命令，在命令中添加“--interactive”参数即可进入交互模式。交互模式根据用户当前输入的内容，提示云服务名称，API的operation，参数及其描述信息，也提供部分参数值的补全功能。

交互式的使用方式如下：
*   交互模式中使用“Tab”或向上箭头、向下箭头键实现待补全内容的上下选择。
*   选中待补全内容后，使用空格键将已选内容追加到当前命令中。
交互式提供多平台支持。进入交互模式后，使用“Ctrl+C”可切换至新命令行，使用“Ctrl+D”可退出交互模式。

交互式可提示和补全如下内容：
*   云服务：
    * 初次进入交互模式后，华为云CLI自动提示云服务及CLI系统命令列表。
    * 所提示的云服务列表中，左列展示华为云服务短名/CLI系统命令，右列展示该云服务的服务名称/该系统命令的描述信息。
*   API：
    * 已输入的云服务/CLI系统命令经校验无误后，华为云CLI继续提示该服务的API列表/该系统命令的子命令（或参数）。
    * 所提示的云服务API列表中，左列展示API的operation名称，右列展示该API的描述信息。
    * 所提示的系统命令列表中，左列展示该系统命令的子命令（或参数），右列展示该子命令（或参数）的描述信息。
    * 若已输入的云服务/CLI系统命令非法，华为云CLI不再提示任何信息。
*   参数：
    * 已输入服务名与API的operation，或已输入CLI系统命令及其子命令经校验无误后，华为云CLI继续提示该API/系统命令子命令的参数列表。    
    * 所提示的参数列表中，左列展示参数名称；右列展示该参数的描述信息。
    * 若已输入API的operation/CLI系统命令子命令非法，或已输入的参数名非法，华为云CLI不再提示任何信息。
*   参数值：
    * 对于提示的部分参数，在参数名后输入等号，交互式会提示该参数可取值或默认值。例如：若调用API的命令中当前输入的参数是“--cli-region=”时，会提示该API的可选region列表。

交互模式下的快捷键
* Ctrl + W：将光标前的单词删除
* Ctrl + K：将光标之后的内容删除
* Ctrl + U：将光标之前的内容删除
* Ctrl + L：清除屏幕
        
使用交互式提示需注意：
1. 若用户尚未添加配置项，或当前使用的配置项中的cli-region值不被命令中的API所支持，用户需先根据华为云CLI的提示，从目标API支持的cli-region列表中选择合适的cli-region值。确定cli-region后，CLI会继续提示该API的参数列表。
2. 交互式提示参数时，除自定义map类型的参数（即：参数名中包含“{*}”的参数）外，已输入的参数不会重复提示；若提示的参数名中有“[N]”，其含义为索引位，请使用数字代替该字符；若提示的参数名中有“{*}”，其含义为自定义key，请使用任意不含“.”的字符串代替该字符。
3. 切换至新命令行后可使用向上箭头和向下箭头浏览已执行命令的历史记录。

## 配置管理
在使用华为云命令行之前，用户需要注册华为云账号，配置管理华为云资源所需的认证信息、region等。
系统配置命令包含系统初始化、配置文件的增删改查等，具体如下表： 

|  系统命令   | 功能简介  |  使用示例
|  ----  | ----  | ----  |  
| hcloud configure init | 初始化并添加配置项'default' | [示例2.1](#初始化并添加配置项'default')
| hcloud configure set  | 修改配置项属性或者新增配置项 | [示例2.2.1 ~ 2.2.6](#修改配置项属性或者新增配置项)
| hcloud configure list | 查询所有配置项 | [示例2.3.1 ~ 2.3.2](#查询所有配置项)
| hcloud configure show | 查询指定配置项 | [示例2.4.1 ~ 2.4.2](#查询指定配置项)
| hcloud configure delete  | 删除指定配置项 | [示例2.5](#删除指定配置项)
| hcloud configure clear  | 删除所有配置项 | [示例2.6](#删除所有配置项)
| hcloud configure test  | 检查配置文件格式 | [示例2.7](#检查配置文件格式)

### 初始化并添加配置项'default'

初次使用CLI需要进行初始化，配置默认的信息，例如AK/SK 、常用region 、默认输出格式等。
华为云命令行默认采用 AK/SK 的认证方式，region可以不输入，AK和SK必须输入。用户可登录华为云[获取AK/SK](https://support.huaweicloud.com/usermanual-hcli/hcli_09_001.html)。

    示例2.1：
    $ hcloud configure init
    Access Key [required]: ******
    Secret Key [required]: ******
    Region Name: cn-north-4

### 修改配置项属性或者新增配置项

配置项增加和修改的命令相同的，区别在于，如果指定的配置项存在则进行修改，不存在则创建一个新的配置项，同时指定的参数也会生效：

*   修改配置项cli-project-Id

华为云大部分操作都需要指定项目id，用户可以登录华为云[获取项目id](https://support.huaweicloud.com/usermanual-hcli/hcli_09_002.html)。

    示例2.2.1：
    $ hcloud configure set --cli-profile=test01 --cli-project-id=06057682********4588f135
    
*   修改配置项认证模式cli-mode：

    用户可以依此[获取token](https://support.huaweicloud.com/usermanual-hcli/hcli_09_004.html)。


    示例2.2.2：
    $ hcloud configure set --cli-profile=test01 --cli-mode=token --cli-region=br-iaas-odin1 --cli-project-id=06057682********4588f135 --cli-x-auth-token=******

    
*   修改配置项cli-region：


    示例2.2.3：
    $ hcloud configure set --cli-profile=test01 --cli-region=cn-north-4
    
    
*   修改AKSK：

    AK 和SK 必须一起修改。


    示例2.2.5：
    $ hcloud configure set --cli-profile=test01 --cli-access-key=****** --cli-secret-key=******
    
注: 配置项可以一次修改多个参数，例如同时修改 cli-project-id 和 cli-region，命令如下： 

    示例2.2.6：
    $ hcloud configure set --cli-profile=test01 --cli-project-id=06057682********4588f135 --cli-region=cn-north-4

### 查询所有配置项

华为云命令行支持多配置文件，通过 list 命令列出所有配置文件，支持 table 格式、json 格式和 tsv 格式输出，默认为 json 格式： 
    
    示例2.3.1：
    $ hcloud configure list [--cli-output=json]
     {
         "language": "cn",
         "current": "default",
         "profiles": [
             {
                "name": "ul",
                 "mode": "AKSK",
                 "accessKeyId": "TES****TAK",
                 "secretAccessKey": "****",
                 "securityToken": "",
                 "xAuthToken": "",
                 "expiresAt": "",
                 "region": "cn-north-4",
                 "projectId": "06057682********4588f135",
                 "domainId": "",
                 "skipSecureVerify": "false",
                 "readTimeout": 10,
                 "connectTimeout": 5,
                 "retryCount": 0
             },
             {
                 "name": "default",
                 "mode": "AKSK",
                 "accessKeyId": "TES****TAK",
                 "secretAccessKey": "****",
                 "securityToken": "",
                 "xAuthToken": "",
                 "expiresAt": "",
                 "region": "cn-north-4",
                 "projectId": "060******************135",
                 "domainId": "",
                 "skipSecureVerify": "false",
                 "readTimeout": 10,
                 "connectTimeout": 5,
                 "retryCount": 0
             }
         ]
     }
     
table 格式和 tsv 格式需要指定 --cli-output 参数：
    
    示例2.3.2：
    $ hcloud configure list --cli-output=table --cli-query=profiles
    +---+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+-------+-------+
    |No.|AccessK|Connect|DomainI|Expires|Mode| Name  |Project|ReadTim|Region |RetryCo|SecretA|Securit|SkipSec|XAuthTo|
    |   | eyId  |Timeout|   d   |  At   |    |       |  Id   | eout  |       |  unt  |ccessKe|yToken |ureVeri|  ken  |
    |   |       |       |       |       |    |       |       |       |       |       |   y   |       |  fy   |       |
    +---+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+-------+-------+
    | 1 |8NV****|   5   |       |       |AKSK|default|060****|  10   |cn-nort|   0   | ****  |       | true  |       |
    |   |  IOV  |       |       |       |    |       |*******|       |  h-4  |       |       |       |       |       |
    |   |       |       |       |       |    |       |*******|       |       |       |       |       |       |       |
    |   |       |       |       |       |    |       |*******|       |       |       |       |       |       |       |
    |   |       |       |       |       |    |       | *40d  |       |       |       |       |       |       |       |
    +---+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+-------+-------+
    | 2 |8NV****|   5   |       |       |AKSK|  ul   |060****|  10   |cn-nort|   0   | ****  |       | false |       |
    |   |  IOV  |       |       |       |    |       |*******|       |  h-4  |       |       |       |       |       |
    |   |       |       |       |       |    |       |*******|       |       |       |       |       |       |       |
    |   |       |       |       |       |    |       |*******|       |       |       |       |       |       |       |
    |   |       |       |       |       |    |       | *40d  |       |       |       |       |       |       |       |
    +---+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+-------+-------+
    
    示例2.3.3：
    $ hcloud configure list --cli-output=tsv --cli-query=profiles[].[name,mode,accessKeyId,region,skipSecureVerify]
      default AKSK    8NV****IOV      cn-north-4   true
      ul      AKSK    8NV****IOV      cn-north-4   false

### 查询指定配置项

查看单个配置文件，通过 --cli-profile 选项指定想查看的配置项名称，支持 table 格式、json 格式和 tsv 格式输出，默认为 json 格式：
 
    示例2.4.1：
    $ hcloud configure show --cli-profile=test01 [--cli-output=json]
        {
          "name": "test01",
          "mode": "AKSK",
          "accessKeyId": "TES****X01",
          "secretAccessKey": "****",
          "securityToken": "",
          "xAuthToken": "",
          "expiresAt": "",
          "region": "cn-north-4",
          "projectId": "06057682********4588f135",
          "domainId": "",
          "skipSecureVerify": "false",
          "readTimeout": 10,
          "connectTimeout": 5,
          "retryCount": 0
        }
        
 table 格式和 tsv 格式需要指定 --cli-output 参数：  
  
      示例2.4.2：
      $ hcloud configure show --cli-profile=test01 --cli-output=table --cli-query="{name:name,mode:mode,projectId:projectId}"
        +---+----+------+--------------------------------+
        |No.|Mode| Name |            Project             |
        +---+----+------+--------------------------------+
        | 1 |AKSK|test01|     06057682********4588f135   |
        +---+----+------+--------------------------------+
      示例2.4.2：
      $ hcloud configure show --cli-profile=test01 --cli-output=tsv --cli-query="{name:name,mode:mode,projectId:projectId}"
        AKSK    test01  06057688b780d5762f6fc01fb35c740d

### 删除指定配置项

    示例2.5：
    $ hcloud configure delete --cli-profile=test
      删除配置项test成功,默认配置项为xxxx

### 删除所有配置项
 
    示例2.6：
    $ hcloud configure clear
      删除配置成功

### 检查配置文件格式

    示例2.7：
    $ hcloud configure test
      配置文件格式正确

## 查询CLI版本
 
 华为云命令行提供了 hcloud version 来查询其版本： 
 
     示例3.1：
     $ hcloud version
     当前版本:2.4.5

## CLI版本更新

华为云命令行支持本地自动更新，运行更新命令可以获取最新的cli版本，自动升级。升级命令如下： 
 
    示例4.1：
    $ hcloud update
    HCloud CLI将升级到最新版本,请您确认是否继续(y/N): y
    升级成功

## 缓存清理

华为云命令行会缓存api调用过程中产生的元数据信息，放置到当前用户的home目录中的 .hcloud 子目录下。
用户可以通过如下命令进行缓存的清理：

    示例5.1：
    $ hcloud meta --clear
    缓存清理成功

## CLI日志管理
华为云CLI支持日志记录和管理功能，华为云CLI会缓存API调用过程中产生的日志信息，日志文件保存目录如下：
*   Windows系统： C:\Users\{您的Windows系统用户名}\.hcloud\log\
*   Linux系统: /home/{当前用户名}/.hcloud/log/
*   Mac系统： /Users/{当前用户名}/.hcloud/log/

日志管理相关参数有：
*   level：日志记录级别，可选值为info、warning、error
*   max-file-size：单个日志文件大小（M）（0表示日志不切分）
*   max-file-num：日志文件保留个数（0表示保留所有日志文件）
*   retention-period：日志文件保留时间（天）（0表示永久保留）
以上各参数在日志配置命令中可任意组合，未配置时默认日志级别为**error**，单个日志文件大小上限为**20M**，日志保留时间为**90**天。

配置日志相关参数的命令如下：

    $ hcloud log set --key1=value1 --key2=value2 ...
    示例6.1：
    $ hcloud log set --level=error --max-file-size=20 --max-file-num=3 --retention-period=30
     设置配置成功

查看日志相关参数的命令如下：

    $ hcloud log show
    示例6.2：
    $ hcloud log show
    {
      "maxFileSize": 20,
      "maxFileNum": 3,
      "logLevel": "error",
      "logRetentionPeriod": 30
    }

 ## CLI模板管理
华为云CLI提供由多个CLI命令组合而成的shell脚本模板，方便用户理清业务逻辑，完成复杂场景下的操作。用户可根据实际需要下载相应的模板，修改后执行即可。
CLI提供模板管理命令，进行模板的查看和下载操作。

    $ hcloud template list
    示例7.1：
    $ hcloud template list
    {
        "count": 6,
        "templates": [
        {
            "description": "基于华为云CLI，以shell脚本模板形式集成CLI调用命令，对弹性云服务器进行管理，覆盖从弹性云服务器的创建（购买）到变更规格、再到删除的整个生命周期。",
            "detail_url": "https://codelabs.developer.huaweicloud.com/codelabs/samples/a6ff22ee******************18fb15",
            "id": "a6ff22ee******************18fb15",
            "title": "使用CLI便捷管理弹性云服务器ECS"
        },
        ...
        {
            "description": "基于华为云CLI，以shell脚本模板形式集成CLI调用命令，对弹性负载均衡ELB进行管理和配置。",
            "detail_url": "https://codelabs.developer.huaweicloud.com/codelabs/samples/e2fb0a65******************0a891b",
            "id": "e2fb0a65******************0a891b",
            "title": "使用CLI便捷管理弹性负载均衡ELB"
        }
        ]
    }

用户可根据查询结果中的模板的“description”了解模板的用途；点击其“detail_url”链接，可跳转至codelabs页面查看模板详情；“id”是模板的唯一标识，用户可根据id值下载对应的模板至本地。
注意：当前华为云CLI模板示例持续开发中，敬请期待。

下载指定模板的命令如下：

    $ hcloud template download --template-id=${templateId} --download-path=${downloadPath}
执行如上命令，可将指定模板下载至指定目录下。若未指定“--download-path”，模板将被默认下载至当前目录下。下载的模板默认名称为其“title”值-时间戳.zip。解压后请根据需要修改和完善该模板的内容，执行即可。

 ## 帮助命令
 
 系统帮助命令提供了华为云命令行的使用方法以及支持的服务。运行以下命令可查看系统帮助： 
 
 获取华为云支持的服务列表、使用方式，命令如下：
 
    示例8.1：
    $ hcloud --help
    
 获取指定服务的信息，命令如下：
 
    $ hcloud <service> --help 
    例如: 获取 ecs 服务的API信息：
    示例8.2： 
    $ hcloud ecs --help
    
 获取指定服务API的信息，命令如下：
 
    $ hcloud <service> <operator> --help
    例如: 获取 ecs 服务 CreateServers 的信息：
    示例8.3：
    hcloud ecs CreateServers --help

## 华为云命令行支持的选项

华为云CLI支持的CLI选项及其功能如下表所示。其中“cli-region”，“cli-access-key”，“cli-secret-key”，“cli-security-token”，“cli-x-auth-token”， “cli-domain-id”，“cli-mode”，“cli-connect-timeout”，“cli-read-timeout”，“cli-retry-count”这些选项值在命令执行时会覆盖配置项中相应的参数值。

*   --help 选项
华为云CLI支持查看命令的帮助信息，例如查看“ServiceStage”服务operation为“CreateProject”的API的帮助信息：


    示例9.1：
    $ hcloud ServiceStage CreateProject --help

*   --debug 选项
华为云CLI支持打印命令执行过程中的关键信息。在命令中添加“--debug”即可：


    示例9.2：
    $ hcloud DCS ListNumberOfInstancesInDifferentStatus --cli-profile=test --debug
    [debug info] 2021/06/11 11:49:08 CliName is hcloud 
    [debug info] 2021/06/11 11:49:08 The values of read timeout and connection timeout are 10s and 5s respectively. 
     ...
    [debug info] 2021/06/11 11:49:10 Url is https://dcs.cn-north-4.myhuaweicloud.com/v2/4ff018c******************df31948/instances/status 
    [debug info] 2021/06/11 11:49:10 API response status code is 200
    {
        "closed_count": 0,
        "closing_count": 0,
        "creating_count": 0,
        "error_count": 0,
        "extending_count": 0,
        "flushing_count": 0,
        "freezing_count": 0,
        "frozen_count": 0,
        "migrating_count": 0,
        "paying_count": 0,
        "restarting_count": 0,
        "restoring_count": 0,
        "running_count": 0,
        "starting_count": 0,
        "upgrading_count": 0
    }
       
*   --cli-region 选项
华为云CLI除了可以从配置项读取region信息外，还可以在命令中传入“--cli-region”选项，如下：


    示例9.3：
    $ hcloud CTS ListQuotas --cli-region="cn-north-4" --project_id="08e38287******************d28228"
    {
     "resources": [
      {
         "quota": 100,
         "used": 0,
         "type": "data_tracker"
      },
      {
         "quota": 1,
         "used": 0,
         "type": "system_tracker"
      }
     ]
    }
注意：不同区域，项目也不同，因此指定区域时，一般需要同时指定项目ID。

*   --cli-username，--cli-password，--cli-domain 选项
华为云CLI支持在命令中添加“--cli-username”，“--cli-password”和“--cli-domain”选项，以无配置方式调用云服务API：


    示例9.4：
    $ hcloud DCS ListInstances --cli-region="cn-north-4" --cli-username=s******1 --cli-password=****** --cli-domain=s******1 --project-id="4ff018c******************df31948"
    {
        "instances": [],
        "instance_num": 0
    }
注意：为保证账号安全，防止密码外泄，当您使用此方式调用云服务API时，建议在命令中[使用custom参数传入用户名密码](https://support.huaweicloud.com/usermanual-hcli/hcli_03_003_02.html)。

*   --cli-access-key，--cli-secret-key，--cli-security-token 选项
华为云CLI支持在命令中添加“--cli-access-key”，“--cli-secret-key”和“--cli-security-token”选项，以无配置方式调用云服务API。

当命令中仅使用“--cli-access-key”和“--cli-secret-key”时，默认识别该AK，SK为永久AK/SK：


    示例9.5.1：
    $ hcloud IAM KeystoneShowProject --cli-region="cn-north-4" --project_id="08e09a6e******************1bb800" --cli-access-key=8NVT************KIOV --cli-secret-key=VHMQjoC**************************lsk3cGf
    {
        "project": {
        "domain_id": "08e09a6e******************1bb800",
        "is_domain": false,
        "parent_id": "08e09a6e******************1bb800",
        "name": "cn-north-4",
        "description": "",
        "links": {
            "next": null,
            "previous": null,
            "self": "https://iam.cn-north-4.myhuaweicloud.com/v3/projects/08e38287******************d28228"
        },
        "id": "08e38287******************d28228",
        "enabled": true
        }
    }

当命令中同时使用“--cli-access-key”，“--cli-secret-key”和“--cli-security-token”时，默认识别该AK，SK为临时AK/SK：


    示例9.5.2：
    $ hcloud IAM KeystoneShowProject --cli-region="cn-north-4" --project_id="08e09a6e******************1bb800" --cli-access-key=5FSU************607T --cli-secret-key=VoyjgLh**************************qRc8pSq --cli-security-token=******
    {
        "project": {
            "domain_id": "08e09a6e******************1bb800",
            "is_domain": false,
            "parent_id": "08e09a6e******************1bb800",
            "name": "cn-north-4",
            "description": "",
            "links": {
              "next": null,
              "previous": null,
              "self": "https://iam.cn-north-4.myhuaweicloud.com/v3/projects/08e38287******************d28228"
            },
            "id": "08e38287******************d28228",
            "enabled": true
        }
    }

*   --cli-x-auth-token 选项
华为云CLI支持在命令中添加“--cli-x-auth-token”选项，以无配置方式调用云服务API。使用命令提示符工具（如cmd.exe）执行如下命令时，可能会因“--cli-x-auth-token”值长度过长导致命令内容粘贴不完整，执行前请确认命令完整性：


    示例9.6：
    $ hcloud IAM KeystoneListProjects --cli-region="cn-north-4" --domain_id="08e09a6e******************1bb800" --cli-x-auth-token=******
    {
        "projects": [
            {
                "domain_id": "08e09a6e******************1bb800",
                "is_domain": false,
                "parent_id": "08e09a6e******************1bb800",
                "name": "af-******-1",
                "description": "",
                "links": {
                "next": null,
                "previous": null,
                "self": "https://iam.cn-north-4.myhuaweicloud.com/v3/projects/0bc674da******************1882ef"
                },
                "id": "0bc674da******************1882ef",
                "enabled": true
            },
            ...
            {
                "domain_id": "08e09a6e******************1bb800",
                "is_domain": false,
                "parent_id": "0b2b4664******************cfee34",
                "name": "sa-******_001",
                "description": "",
                "links": {
                "next": null,
                "previous": null,
                "self": "https://iam.cn-north-4.myhuaweicloud.com/v3/projects/0bc674da******************1882ef"
                },
                "id": "0bc674da******************1882ef",
                "enabled": true
            }
        ],
        "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.cn-north-4.myhuaweicloud.com/v3/projects"
        }
    }

*   --cli-domain-id 选项
华为云CLI以AKSK模式调用全局服务的API时，除需要AK，SK之外，还需要账号ID（即cli-domain-id）。华为云CLI会在调用API的过程中根据用户认证信息自动获取账号ID，用户也可在命令中添加“--cli-domain-id”选项，如下：


    示例9.7：
    $ hcloud SMS ListServers --cli-region="ap-southeast-1" --cli-domain-id="08e09a6e******************1bb800"
    {
        "count" : 5,
        "source_servers" : [{
                "id" : "7583****-****-****-****-****c1576a75",
                "ip" : "192.***.**.**",
                "name" : "sms-****",
                "hostname" : "sms-****",
                "enterprise_project_id" : 0,
                "add_date" : 1598417717000,
                "os_type" : "WINDOWS",
                "os_version" : "WINDOWS2008_R2_64BIT",
                "oem_system" : false,
                "state" : "finished",
                "connected" : true,
                "cpu_quantity" : 1,
                "memory" : 2146557952,
                "current_task" : {
                    "id" : "57ea****-****-****-****-****1de60676",
                    "name" : "*************",
                    "type" : "MIGRATE_BLOCK",
                    "state" : "MIGRATE_SUCCESS",
                    "estimate_complete_time" : null,
                    "start_date" : 1598417771000,
                    "speed_limit" : 0,
                    "migrate_speed" : 0,
                    "start_target_server" : true,
                    "vm_template_id" : "2688****-****-****-****-****d69ccc13",
                    "region_id" : "region_id",
                    "project_name" : "project_name",
                    "project_id" : "b276e6fb******************745ce9",
                    "target_server" : {
                        "vm_id" : "23d74****-****-****-****-****f79b8260",
                        "name" : "sms-****"
                    },
                    "log_collect_status" : "INIT",
                    "exist_server" : false,
                    "use_public_ip" : true,
                    "clone_server" : null,
                    "remain_seconds" : null
                },
                "checks" : [{
                        "id" : 5*****,
                        "params" : [""],
                        "name" : "OS_VERSION",
                        "result" : "OK",
                        "error_code" : null,
                        "error_or_warn" : null,
                        "error_params" : ""
                    },
                      ...
                      {
                        "id" : 5*****,,
                        "params" : [""],
                        "name" : "ACCOUNT_RIGHTS",
                        "result" : "OK",
                        "error_code" : null,
                        "error_or_warn" : null,
                        "error_params" : ""
                    }
                ],
                "init_target_server" : {
                    "disks" : [{
                            "name" : "Disk 0",
                            "size" : 42949672960,
                            "device_use" : "OS"
                        }
                    ]
                },
                "replicatesize" : 0,
                "stage_action_time" : 1598419352959,
                "totalsize" : 0,
                "last_visit_time" : 1598434312002,
                "migration_cycle" : "cutovered",
                "state_action_time" : 1598419352959
            },
             ...
        ]
    }

*   --cli-profile 选项
华为云CLI支持多配置项，用户可将常用的AK/SK，区域等信息保存到配置项中，使用时通过“--cli-profile”指定目标配置项的名称即可。如下：


    示例9.8：
    $ hcloud DCS ListInstances --cli-profile=test

*   --cli-mode 选项
华为云CLI的配置项支持AKSK、token两种认证模式，推荐使用AKSK。当使用的配置项同时配置了AK/SK和cli-x-auth-token时，用户可使用“--cli-mode”选项来指定配置项的认证模式：


    示例9.9：
    $ hcloud DCS ListAvailableZones --cli-profile=test --cli-mode=AKSK
注意：若配置项的认证模式为“AKSK”，则配置时命令中“--cli-access-key”和“--cli-secret-key”的值不能为空；若配置项的认证模式为“token”，则配置时命令中“--cli-x-auth-token”的值不能为空。

*   --cli-output，--cli-query，--cli-output-num 选项
通过华为云CLI调用云服务API，默认会返回json格式的调用结果。华为云CLI还支持table、tsv输出格式，通过cli-output指定输出格式，通过cli-query对返回的json结果进行过滤。如下：
以默认的json格式输出原调用结果：


    示例9.10.1：
    $ hcloud vpc listvpcs/v2 --cli-region=cn-north-4
      {
        "vpcs": [
          {
            "id": "0447****-****-****-****-****f5d62c",
            "name": "vpc-55cb",
            "description": "",
            "cidr": "172.16.0.0/24",
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          },
          {
            "id": "118d****-****-****-****-****735293",
            "name": "huaweicloud_vpc_01",
            "description": "",
            "cidr": "192.168.0.0/17",
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          },
          {
            "id": "442b****-****-****-****-****603f20",
            "name": "",
            "description": "基于Python2编&写的hello world小程序",
            "cidr": "192.168.0.0/16",
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          },
          {
            "id": "517a****-****-****-****-****359213",
            "name": "test",
            "description": "you&me",
            "cidr": null,
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          },
          {
            "id": "702d****-****-****-****-****1b04b1",
            "name": "vpc-ef57",
            "description": "",
            "cidr": "192.168.0.0/16",
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          },
          {
            "id": "7c9e****-****-****-****-****fd6b57",
            "name": "tehehest",
            "description": "you&44me",
            "cidr": null,
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          },
          {
            "id": "f610****-****-****-****-****f4e455",
            "name": "vpc-default",
            "description": "vpc-default",
            "cidr": "192.168.0.0/16",
            "status": "OK",
            "routes": [],
            "enterprise_project_id": "0"
          }
        ]
      }
注意：以table输出调用结果时，“--cli-output-num”指定是否打印表格行号，默认值为true，如下图所示。table输出的其他注意事项参见[常见问题](https://support.huaweicloud.com/hcli_faq/hcli_23.html)。


    示例9.10.2：
  $ hcloud vpc listvpcs/v2 --cli-region=cn-north-4 --cli-output=table --cli-query=vpcs
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    |No.|      Cidr       |            Description            |Enterprise_project_id|                 Id                 |        Name        |Routes|Status|
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 1 |  172.16.0.0/24  |                                   |          0          |0447****-****-****-****-****7f5d62c|      vpc-55cb      |  []  |  OK  |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 2 | 192.168.0.0/17  |                                   |          0          |118d****-****-****-****-****735293| huaweicloud_vpc_01 |  []  |  OK  |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 3 | 192.168.0.0/16  | 基于Python2编&写的hello world小程 |          0           |442b****-****-****-****-****1603f20|                    |  []  |  OK  |
    |   |                 |                序                 |                     |                                    |                    |      |      |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 4 |                 |              you&me               |          0          |517a****-****-****-****-****b359213|        test        |  []  |  OK  |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 5 | 192.168.0.0/16  |                                   |          0          |702d****-****-****-****-****01b04b1|      vpc-ef57      |  []  |  OK  |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 6 |                 |             you&44me              |          0          |7c9e****-****-****-****-****5fd6b57|      tehehest      |  []  |  OK  |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+
    | 7 | 192.168.0.0/16  |            vpc-default            |          0          |f610****-****-****-****-****f4e455|    vpc-default     |  []  |  OK  |
    +---+-----------------+-----------------------------------+---------------------+------------------------------------+--------------------+------+------+


    示例9.10.3：
    $ hcloud vpc listvpcs/v2 --cli-region=cn-north-4 --cli-output=tsv --cli-query=vpcs
      172.16.0.0/24           0       0447fb2d-1a9a-461d-987a-e51567f5d62c    vpc-55cb        OK
      192.168.0.0/17          0       118d7bf2-dc24-4335-a949-d261e8735293    huaweicloud_vpc_01      OK
      192.168.0.0/16  基于Python2编&写的hello world小程序     0       442b391e-f153-42c4-976e-25e86d603f20            OK
              you&me  0       517a9e47-5bb5-4e7a-8ccf-18de0b359213    test    OK
      192.168.0.0/16          0       702d85bc-a160-4a17-8f48-a324401b04b1    vpc-ef57        OK
              you&44me        0       7c9e3300-fbef-443a-bbc4-195265fd6b57    tehehest        OK
      192.168.0.0/16  vpc-default     0       f610aac8-4ff3-4cc7-82fc-6445b3f4e455    vpc-default     OK
      
      
*   --cli-json-filter 选项
通过华为云CLI调用云服务API，默认会返回json格式的调用结果。CLI支持使用“--cli-json-filter”选项对json结果执行JMESPath查询，方便提炼其中的关键信息，如下：
以默认的json格式输出原调用结果：


    示例9.11.1：
    $ hcloud FunctionGraph ListDependencies --cli-region="cn-east-3" --project_id="08e09a6e***************d57af62b9"
    {
        "dependencies": [
            {
                "id": "2620****-****-****-****-****5ac335fa",
                "owner": "public",
                "link": "https://functionstorage-cn-east-3.obs.cn-east-3.myhuaweicloud.com/depends/public/2620****-****-****-****-****5ac335fa.zip",
                "runtime": "Python3.6",
                "etag": "e2ab7****************0b42a896f99",
                "size": 2442764,
                "name": "pillow-7.1.2",
                "description": "{\"zh-cn\":\"Python图像处理库，支持多种文件格式，并提供了强大的图像处理和图形处理能力\",\"en-us\":\"The Python imaging library (PIL) is a free library for processing different image file formats.\"}"
            },
            ...
            {
                "id": "800e****-****-****-****-****3ea5f80f",
                "owner": "public",
                "link": "https://function-community.obs.cn-north-1.myhuaweicloud.com/dependencies/python/op*********-********2.7-1.0.27.zip",
                "runtime": "Python2.7",
                "etag": "cb32942e****************67e4cd17-2",
                "size": 8551692,
                "name": "huaweicloudsdk-python2.7-1.0.27",
                "description": "{\"zh-cn\":\"华为云 Python SDK 让您无需关心请求细节即可快速使用云服务器、虚拟私有云等多个华为云服务。\",\"en-us\":\"The HuaweiCloud Java SDK allows you to easily work with Huawei Cloud services such as Elastic Compute Service (ECS) and Virtual Private Cloud (VPC) without the need to handle API related tasks.\"}"
            }
        ],
        "next_marker": 11,
        "count": 11
    }
使用“--cli-json-filter”对原json结果的内容执行JMESPath查询，获取每个dependencies元素的“id”和“name”，并将其重命名为“Dependence_Id”和“Dependence_Name”：


    示例9.11.2：
    $ hcloud FunctionGraph ListDependencies --cli-region="cn-east-3" --project_id="08e09a6e***************d57af62b9" --cli-json-filter="dependencies[].{Dependence_Id:id,Dependence_Name:name}"
    [
        {
            "Dependence_Id": "2620****-****-****-****-****5ac335fa",
            "Dependence_Name": "pillow-7.1.2"
        },
        ...
        {
            "Dependence_Id": "800e****-****-****-****-****3ea5f80f",
            "Dependence_Name": "huaweicloudsdk-python2.7-1.0.27"
        }
    ]
注意：了解更多json-filter的用法请参考[常见问题](https://support.huaweicloud.com/hcli_faq/hcli_19_007.html)。

*   --cli-jsonInput 选项

华为云命令行除了支持参数输入，也可以支持json的输入，如果输入参数过多，可选择以文件的形式输入参数：


    示例9.12.1：
    $ hcloud cci createService --cli-jsonInput=D:\\HCLI\\workspace\\work\\HWCLI\\createService.json --cli-profile=cci
    {
        "kind": "Service",
        "apiVersion": "v1",
        "metadata": {
            "name": "deployment-cli-test",
            "namespace": "namespace-cli-test",
            "selfLink": "/api/v1/namespaces/namespace-cli-test/services/deployment-cli-test",
            "uid": "7ac138f1-3770******f41d6bbc0d23",
            "resourceVersion": "787863283",
            "creationTimestamp": "2020-01-15T08:24:42Z",
            "labels": {
                "app": "deployment-cli-test",
                "tenant.kubernetes.io/domain-id": "0680ecf13f******efc008f53af900",
                "tenant.kubernetes.io/project-id": "0680f28b9******f51c008da81953b"
            },
            "annotations": {
                "kubernetes.io/elb.id": "a9f844be-79f3******800e67cbd6fb",
                "kubernetes.io/elb.ip": "*.*.*.*",
                "tenant.kubernetes.io/domain-id": "0680ecf13f******efc008f53af900",
                "tenant.kubernetes.io/project-id": "0680f28b9******f51c008da81953b"
            }
        },
        "spec": {
            "ports": [
                {
                    "name": "service0",
                    "protocol": "TCP",
                    "port": "****",
                    "targetPort": ****,
                    "nodePort": "****"
                }
            ],
            "selector": {
                "app": "deployment-cli-test"
            },
            "clusterIP": "*.*.*.*",
            "type": "LoadBalancer",
            "sessionAffinity": "None",
            "externalTrafficPolicy": "Cluster"
        },
        "status": {
            "loadBalancer": {}
        }
    }


json文本的参数输入格式如下，根据参数在请求中的位置形成json格式参数，参数位置有path、query、body、formData、header、cookie，如果没有可以省略，如下：


    示例9.12.2：
    {
        "path": {
            "namespace": "namespace-cli-test"
        },
        "body": {
            "apiVersion": "v1",
            "kind": "Service",
            "metadata": {
                "name": "deployment-cli-test",
                "labels": {
                    "app": "deployment-cli-test"
                },
                "annotations": {
                    "kubernetes.io/elb.id": "a9f844be-79f3******800e67cbd6fb",
                    "kubernetes.io/elb.ip": "*.*.*.*"
                }
            },
            "spec": {
                "selector": {
                    "app": "deployment-cli-test"
                },
                "ports": [
                    {
                        "name": "service0",
                        "targetPort": ****,
                        "port": "****",
                        "protocol": "TCP"
                    }
                ],
                "type": "LoadBalancer"
            }
        }
    }
 
 *   --cli-connect-timeout，--cli-read-timeout 选项
 cli-connect-timeout，cli-read-timeout 选项用于设置请求超时时间。其中请求连接超时时间“--cli-connect-timeout”默认值为5秒，I/O超时时间“--cli-read-timeout”默认值为10秒：
 
    示例9.13：
    $ hcloud RDS CreateConfiguration --cli-region="cn-north-4" --project_id="4ff018c******************df31948" --datastore.type="MySQL" --datastore.version="5.7" --values.max_connections="10" --name="test-001" --description="test create configuration" --cli-connect-timeout=10 --cli-read-timeout=2
注意：命令中可同时使用“--cli-connect-timeout”和“--cli-read-timeout”选项，也可只使用其一。

 *   --dryrun 选项
dryrun选项用于检查所传入命令的正确性。在命令中添加“--dryrun”选项，执行校验后打印请求包体，跳过实际运行，不调用目标API：


    示例9.14：
    $ hcloud FunctionGraph CreateEvent --cli-region="cn-north-4" --function_urn="test_001" --project_id="4ff018c******************df31948" --name="event-*******" --content="ewogICAgImJv***************0Q29udGV4d" --dryrun
    ---------------------------- dry-run模式跳过实际运行,当前请求为: ----------------------------
    POST https://functiongraph.cn-north-7.ulanqab.huawei.com/v2/4ff018c******************df31948/fgs/functions/test_001/events
    Content-Type: application/json
    X-Sdk-Date: 20201109T114739Z
    Authorization: ****
    
    {
        "content": "ewogICAgImJv***************0Q29udGV4d",
        "name": "event-*******"
    }
 
 *   --cli-retry-count 选项
 retry-count选项用于指定请求连接重试次数。即：在请求超时（因网络连接问题导致请求失败）的情况下会自动重试。“--cli-retry-count”的默认取值为0次，参数取值范围为0~5次：
 若因网络连接问题导致请求失败，CLI会提示如下信息：      


    示例9.15：
    $ hcloud DDM ListEngines --cli-region="cn-north-4" --project_id="08e382873800f38b2f19c01d69d28228" --cli-retry-count=3
    [OPENAPI_ERROR]连接超时4次(重试3次)请检查网络连通性
若网络连接正常，则可成功返回：


    示例8.16：
    $ hcloud DDM ListEngines --cli-region="cn-north-4" --project_id="08e382873800f38b2f19c01d69d28228" --cli-retry-count=3
    {
        "engineGroups": [
            {
                "id": "44b3****-****-****-****-****8c7edb81",
                "name": "ddm",
                "version": "3.0.4.3",
                "supportAzs": [
                    {
                        "code": "cn-north-4a",
                        "name": "cn-north-4a",
                        "favored": false
                    },
                    ...
                    {
                        "code": "cn-north-4g",
                        "name": "AZ7",
                        "favored": false
                    }
                ]
            },
            {
                "id": "c797****-****-****-****-****2f22a829",
                "name": "ddm",
                "version": "2.4.1.11",
                "supportAzs": [
                    {
                        "code": "cn-north-4a",
                        "name": "cn-north-4a",
                        "favored": false
                    },
                    ...
                    {
                        "code": "cn-north-4g",
                        "name": "AZ7",
                        "favored": false
                    }
                ]
            }
        ],
        "offset": 0,
        "limit": 128,
        "total": 2
    }
  
 *   --cli-skip-secure-verify 选项
cli-skip-secure-verify选项用于指定是否跳过https请求证书验证(不建议)。当用户已配置HTTP代理，使用CLI调用云服务的API时，可能会因证书校验失败，导致请求报错x509。用户可在命令中添加“--cli-skip-secure-verify=true”后执行原命令。执行时CLI会向用户交互以确认是否跳过https请求证书验证：


    示例9.17：
    $ hcloud ECS ListServerInterfaces --cli-region="cn-north-4" --project_id="0dd8cb41******************a84546" --server_id="d20c****-****-****-****-****dee32928" --cli-skip-secure-verify=true
    使用`--cli-skip-secure-verify=true`跳过https请求证书验证会导致您的隐私数据暴露在公网,有被外部窃取的风险,请确认是否跳过(y/N): y
    {
        "attachableQuantity" : {
            "free_nic" : 0
        },
        "interfaceAttachments" : [{
                "port_state" : "ACTIVE",
                "fixed_ips" : [{
                        "subnet_id" : "b224****-****-****-****-****c7fef087",
                        "ip_address" : "192.***.***.***"
                    }
                ],
                "net_id" : "d5df****-****-****-****-****4955c724",
                "port_id" : "828c****-****-****-****-****12cdf4e9",
                "mac_addr" : "fa:**:**:**:**:**",
                "delete_on_termination" : true,
                "driver_mode" : null,
                "min_rate" : null,
                "multiqueue_num" : null,
                "pci_address" : null
            }
        ]
    }

## <span id = "无配置使用">无配置使用方式</span>
华为云CLI既可以使用配置项调用云服务API，也提供了无配置的操作方式，用户可以通过如下认证方式直接调用云服务API：

* 访问密钥（永久AK/SK）方式
    用户可以在命令中直接输入永久AK/SK调用云服务API：


    示例10.1： 
    $ hcloud dcs ListAvailableZones --cli-region=cn-north-4 --cli-access-key=******  --cli-secret-key=******


* 用户名密码方式
    用户可以在命令中直接输入IAM用户名（cli-username）、IAM用户密码（cli-password）、IAM用户所属[账号名](https://support.huaweicloud.com/usermanual-hcli/hcli_09_002.html)（cli-domain）调用云服务API：


    示例10.2： 
    $ hcloud dcs ListAvailableZones --cli-region=cn-north-4 --cli-username=****** --cli-password=****** --cli-domain=****** --cli-project-id=06057682********4588f135
    
 注： 其中项目id是非必选的，如果调用的华为云服务API可以不指定项目id，则用户可以省略 --cli-project-id 参数。为保证账号安全，防止密码外泄，当您使用此方式调用云服务API时，建议在命令中[使用custom参数传入用户名密码](https://support.huaweicloud.com/usermanual-hcli/hcli_03_003_02.html)。
 
* 临时安全凭证（临时AK/SK和SecurityToken）方式
    用户可以在命令中直接输入临时AK/SK和SecurityToken调用云服务API：
    
    
    示例10.3： 
    $ hcloud DCS ListAvailableZones --cli-region=cn-north-4 --cli-access-key=5FSU************607T --cli-secret-key=VoyjgLh**************************qRc8pSq --cli-security-token=******

* 访问令牌（cli-x-auth-token）方式
    用户可以在命令中直接输入cli-x-auth-token调用云服务API：
    
    
    示例10.4： 
    $ hcloud DCS ListInstances --cli-region=cn-north-4 --cli-x-auth-token=******
    
* 委托给弹性云（ECS）服务器方式
    如果您需要在弹性云（ECS）服务器中使用华为云CLI，您可以在IAM对该弹性云服务器进行云服务委托授权，并在相应的弹性云服务器的详情页面“管理信息 > 委托”栏目中添加委托。建立委托后，在ECS服务器中使用华为云CLI时，若用户未添加配置项，CLI会自动获取临时的AK/SK和SecurityToken用于认证。
    
    详细操作请参考[委托其他云服务管理资源](https://support.huaweicloud.com/usermanual-iam/iam_06_0004.html)。