# 华为云命令行系统命令使用说明

## 简介
华为云命令行工具提供丰富的产品和API集成能力，支持已上线华为云产品和API，与API一致的命令名和参数格式，支持自动升级保持与云服务开放API同步。

华为云命令行工具提供了以下系统级命令: [使用华为云命令行](#使用华为云命令行)、[配置管理](#配置管理)、[工具版本查询](#工具版本查询)、[自动更新](#自动更新)、[缓存清理](#缓存清理)、[历史命令查询](#历史命令查询)、[帮助命令](#帮助命令)，另附[华为云命令行支持的选项](#华为云命令行支持的选项)，[无配置使用方式](#无配置使用方式)。下面将分别介绍。

## 使用华为云命令行

### 华为云命令格式如下：

    hcloud [options] <Service> <Operation> [Parameters]
    命令说明：
    Service对应产品短名，如ecs、obs等；
    Operation对应产品API，与API名称一致，如CreateServers；
    Parameters对应Headers、Params、Body中的参数，复杂结构采用“.”连接，数组采用server.n.id表示，如--server.1.id=1 --server.2.id=2，与API参数名一一对应；
    
例如：

    示例1.1：
    $ hcloud vpc ListVpcs --access-key=H9NNFDXXXXXXXXG65MXW --secret-key=Mls73EPXXXXXXXXHbe4KQbAVPowqFVCDFpTZOe58 --region=br-iaas-odin1 --project_id=06057682XXXXXXXX2f20c0134588f135
    {
        "vpcs": [
            {
                "id": "007eecda-XXXX-XXXX-bf99-24910aacaa89",
                "name": "Vpc_test97XXXX389",
                "description": "this is test",
                "cidr": null,
                "status": "OK",
                "routes": [],
                "enterprise_project_id": "0"
            },
            {
                "id": "007eecda-XXXX-XXXX-bf99-24910aacaa89",
                "name": "Vpc_test97XXXX389",
                "description": "this is test",
                "cidr": null,
                "status": "OK",
                "routes": [],
                "enterprise_project_id": "0"
            },
            ......
        ]
    }

### 鉴权信息配置        
华为云命令行工具支持 配置文件方式 和 命令行参数方式 传递鉴权信息：

1、配置文件方式

初次使用华为云命令行工具需要进行初始化，配置默认的信息，例如AK/SK 、常用region、默认输出格式等。

华为云命令行默认采用AK/SK的认证方式，AK和SK必须输入。用户可登录华为云[获取AK/SK](https://support.huaweicloud.com/iam_faq/iam_01_0618.html)。
详见[示例2.1](#示例2.1)。
    
2、命令行参数方式

华为云命令行除了可以使用配置文件进行openAPI的远程调用之外，同时也提供了无配置的操作方式，用户可以通过AK/SK或者用户名密码的方式直接进行openAPI的远程调用。

[如何获取domain_name、project_name和project_id ?](https://support.huaweicloud.com/devg-sdk/sdk_05_0003.html)

AK/SK方式 用户可以直接输入 ak/sk 进行openAPI的远程调用：

    示例1.2：
    $ hcloud ecs NovaListAvailabilityZones --region=cn-north-1 --access-key=XXX --secret-key=XXX

用户名密码方式 用户可以直接输入 IAM 用户名、密码、域账号、项目id：

    示例1.3：
    $ hcloud ecs NovaListAvailabilityZones --region=cn-north-1 --username=user --password=password --domain=domain_name --project-id=123

注： 其中项目id是非必选的，如果调用的openAPI可以不指定项目id，则用户可以省略 --project-id 参数。

## 配置管理
在使用华为云命令行之前，用户需要注册华为云账号，配置管理华为云资源所需的认证信息、region等。
系统配置命令包含系统初始化、配置文件的增删改查等，具体如下表： 

|  系统命令   | 功能简介  |  使用示例
|  ----  | ----  | ----  |  
| hcloud configure init | 系统初始化 | [示例2.1](#系统初始化)
| hcloud configure set  | 配置项增加或修改 | [示例2.2.1 ~ 2.2.6](#配置项增加或修改)
| hcloud configure list | 配置项列表查询 | [示例2.3.1 ~ 2.3.2](#配置项列表查询)
| hcloud configure show | 配置项查看 | [示例2.4.1 ~ 2.4.2](#配置项查看)
| hcloud configure delete  | 配置项删除 | [示例2.5](#配置项删除)


### <span id = "系统初始化">系统初始化</span>

初次使用CLI需要进行初始化，配置默认的信息，例如AK/SK 、常用region 、默认输出格式等。
华为云命令行默认采用 AK/SK 的认证方式，region 和 output 都有默认值，可以不输入，AK和SK必须输入。用户可登录华为云[获取AK/SK](https://support.huaweicloud.com/iam_faq/iam_01_0618.html)。
<span id = "示例2.1"></span>

    示例2.1：
    $ hcloud configure init
    Access Key[]: JCM2B*******SIWM
    Secret Key[]: FAHkrXm3***********NmXjj5GnCkeqRI
    Default Region Name[cn-north-1]: cn-north-1
    Default Output Format [json]: json

### <span id = "配置项增加或修改">配置项增加或修改</span>

配置项增加和修改的命令相同的，区别在于，如果指定的配置项存在则进行修改，不存在则创建一个新的配置项，同时指定的参数也会生效：

*   修改配置项projectId

华为云大部分操作都需要指定项目id，用户可以登录华为云[获取项目id](https://support.huaweicloud.com/cph_faq/cph_faq_0004.html)。

    示例2.2.1：
    $ hcloud configure set --profile=aoding --project-id=068119467**********dc01f0af89d2e
    
*   修改配置项认证模式：

    用户可以登录华为云[获取token](https://support.huaweicloud.com/api-iam/iam_30_0001.html#iam_30_0001__zh-cn_topic_0221482476_response_Rs31TokenCatalogArritemEndpointsArritem)。


    示例2.2.2：
    $ hcloud configure set --profile=aoding --mode=token --region=br-iaas-odin1 --project-id=06057688b7********6fc01fb35c740d --X-Auth-Token=MIIRTwYJKoZIhvcNAQcCoIIRQDC********xDT9fBgkqhkiG9c3NkIiiwUuOW2Sg==

    
*   修改配置项region：


    示例2.2.3：
    $ hcloud configure set --profile=aoding --region=cn-north-1
    
*   修改配置项输出格式：


    示例2.2.4：
    $ hcloud configure set --profile=aoding --output=table
    
*   修改AKSK：

    AK 和SK 必须一起修改。


    示例2.2.5：
    $ hcloud configure set --profile=aoding --access-key=ASDHKFI --secret-key=HUIGHIGasdfhkoihsdfGHIH
    
注: 配置项可以一次修改多个，例如同时修改 project 和 region，命令如下： 

    示例2.2.6：
    $ hcloud configure set --profile=aoding --project-id=068119467**********dc01f0af89d2e --region=cn-north-1

### <span id = "配置项列表查询">配置项列表查询</span>

华为云命令行支持多配置文件，通过 list 命令列出所有配置文件，支持 table 格式和 json 格式输出，默认为 table 格式： 
    
    示例2.3.1：
    $ hcloud configure list
     ----------------------------------------------------------
     name           :  default
     mode           :  AKSK
     accessKeyId    :  rMKx8nd9xNWKFNp********YG0jJRvKxA4jcdxrkfWQ=
     secretAccessKey:  X1AQrfhFa3ah+********i1G0BlOanYqXmk7wARfHEO7Pb2kBfkDxivP7Egk
     region         :  ap-southeast-1
     projectId      :  068119467**********dc01f0af89d2e
     output         :  json
     ----------------------------------------------------------
     name           :  aoding
     mode           :  AKSK
     accessKeyId    :  vFsEuxMOeoxt7mP4g********s9S/4YR8BwaEJO81aY=
     secretAccessKey:  jNC0NlpV0CH3L1ibB+********4htRtdJNDnslDU4egnDITod+6p/496kxjc9xp
     region         :  cn-north-1
     projectId      :  0605768**********0134588f135
     output         :  json
     ----------------------------------------------------------

json 格式需要指定 --output 参数：

    示例2.3.2：
    $ hcloud configure list --output=json
     ----------------------------------------------------------
     {
       "name": "default",
       "mode": "AKSK",
       "accessKeyId": "rMKx8nd9xNWKFNp********YG0jJRvKxA4jcdxrkfWQ=",
       "secretAccessKey": "X1AQrfhFa3ah+********i1G0BlOanYqXmk7wARfHEO7Pb2kBfkDxivP7Egk",
       "xDomainToken": "",
       "xAuthToken": "",
       "expiresAt": "",
       "region": "ap-southeast-1",
       "projectId": "068119467e002********c01f0af89d2e",
       "language": "cn",
       "output": "json"
     }
     ----------------------------------------------------------
     {
       "name": "aoding",
       "mode": "AKSK",
       "accessKeyId": "vFsEuxMOeoxt7mP4g********s9S/4YR8BwaEJO81aY=",
       "secretAccessKey": "jNC0NlpV0CH3L1ibB+********4htRtdJNDnslDU4egnDITod+6p/496kxjc9xp",
       "xDomainToken": "",
       "xAuthToken": "",
       "expiresAt": "",
       "region": "cn-north-1",
       "projectId": "060576828680********0c0134588f135",
       "language": "cn",
       "output": "json"
     }
     ----------------------------------------------------------

### <span id = "配置项查看">配置项查看</span>

查看单个配置文件，通过 --profile 选项指定想查看的配置项名称，支持 table 格式和 json 格式输出，默认为 table 格式：
 
    示例2.4.1：
    $ hcloud configure show --profile=aoding
      name           :  aoding
      mode           :  AKSK
      accessKeyId    :  H9NNF*******G65MXW
      secretAccessKey:  Mls73E****************************TZOe58
      region         :  cn-north-1
      projectId      :  0605768**********0134588f135
      output         :  json

json 格式 需要指定 --output 参数：

    示例2.4.2：
    $ hcloud configure show --profile=aoding --output=json
    {
      "name": "aoding",
      "mode": "AKSK",
      "accessKeyId": "vFsEuxMOeoxt7mP4g********s9S/4YR8BwaEJO81aY=",
      "secretAccessKey": "jNC0NlpV0CH3L1ibB+********4htRtdJNDnslDU4egnDITod+6p/496kxjc9xp",
      "xDomainToken": "",
      "xAuthToken": "",
      "expiresAt": "",
      "region": "cn-north-1",
      "projectId": "0605768**********0134588f135",
      "language": "cn",
      "output": "json"
    }

### <span id = "配置项删除">配置项删除</span>

    示例2.5：
    $ hcloud configure delete --profile=test

 ## <span id = "工具版本查询">工具版本查询</span>
 
 华为云命令行提供了 hcloud version 来查询其版本： 
 
     示例3.1：
     $ hcloud version
     1.0.1

## <span id = "自动更新">自动更新</span>

华为云命令行支持本地自动更新，运行更新命令可以获取最新的cli版本，自动升级。升级命令如下： 
 
    示例3.1：
    $ hcloud update
    CLI工具将升级到最新版本，请您确认是否继续(Y/N)
    y
    升级成功


## <span id = "缓存清理">缓存清理</span>

华为云命令行会缓存api调用过程中产生的元数据信息，放置到当前用户的home目录中的 .hcloud 子目录下。
用户可以通过如下命令进行缓存的清理：

    示例4.1：
    $ hcloud meta --clear
    缓存清理成功


## <span id = "历史命令查询">历史命令查询</span>

华为云命令行提供了历史命令记录查询功能，便于用户回溯历史命令执行情况，用户可运行hcloud history查询历史命令： 

    示例5.1：
    $ hcloud  history
    2020-01-02 14:28:15.720    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success
    2020-01-02 14:47:37.019    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success
    2020-01-02 15:18:30.812    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success
    2020-01-02 15:30:55.770    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    failed
    2020-01-02 15:36:58.783    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success

 华为云命令行工具会记录已经执行的服务命令信息，包括时间、具体命令、执行结果等三个基本信息。
 

 ## <span id = "帮助命令">帮助命令</span>
 
 系统帮助命令提供了华为云命令行的使用方法以及支持的服务。运行以下命令可查看系统帮助： 
 
 获取华为云支持的服务列表、使用方式，命令如下：
 
    示例6.1：
    $ hcloud --help
    
 获取指定服务的信息，命令如下：
 
    $ hcloud service --help 
    例如: 获取 ecs 服务的API信息：
    示例6.2： 
    $ hcloud ecs --help
    
 获取指定服务API的信息，命令如下：
 
    $ hcloud service operator --help
    例如: 获取 ecs 服务 CreateServers 的信息：
    示例6.3：
    hcloud ecs CreateServers --help

## <span id = "华为云命令行支持的选项">华为云命令行支持的选项</span>

华为云命令行的命令执行是基于默认配置文件的，用户第一次使用需要配置一些常用参数，这些参数以配置文件的形式保存在本地。同时华为云命令行也支持在具体命令执行的时候指定一个或者多个配置参数，这些参数值会覆盖在配置文件中的参数值。

*   --region 选项

华为云命令行除了可以从配置文件读取region信息外，还可以显示指定操作的region 信息，如：

    示例7.1：
    $ hcloud ecs NovaListAvailabilityZones --region==ap-southeast-1

*   --project 选项

华为云命令行除了可以从配置文件读取project信息外，还可以显示地指定操作的project信息，如：

    示例7.2：
    $ hcloud ecs ShowServer --server_id=0439ce2d-2974-4e12-9699-e3a33ca9a5f7  --project-id=068119467e098987sdf2dc01f0af89d2e

*   --output 选项

华为云服务的 response 默认会返回 json 格式的数据，有些信息除了冗余显示，还不方便阅读。因此，华为云命令行工具提供了不同的显示格式。
主要有简化版 json 格式和 table 格式，如下：
json 格式输出：

    示例7.3：
    $ hcloud ecs ListServersDetails --page=1 --profile=aoding 
    {
        "count": "2",
        "servers": [
            {
                "index": 0,
                "id": "dedb8886-af1d-XXXX-XXXX-ce22bc73966d",
                "name": "ecs-li",
                "addresses": "192.168.0.204",
                "status": "ACTIVE"
            },
            {
                "index": 1,
                "id": "cc63706a-a5d9-XXXX-XXXX-1586c4b2bd42",
                "name": "hcloudTest4",
                "addresses": "192.168.0.182",
                "status": "ACTIVE"
            }
        ]
    }
table 格式输出：

    示例7.4：
    $ hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table
    ┌─────┬────────────────────────────────────┬────────────────────┬────────────────────────────────┬───────┐
    │Index│                 Id                 │        Name        │           Addresses            │Status │
    ├─────┼────────────────────────────────────┼────────────────────┼────────────────────────────────┼───────┤
    │1    │dedb8886-af1d-XXXX-XXXX-ce22bc73966d│ecs-li              │192.168.0.204                   │ACTIVE │
    ├ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─┤
    │2    │cc63706a-a5d9-XXXX-XXXX-1586c4b2bd42│hcloudTest4         │192.168.0.182                   │ACTIVE │
    └─────┴────────────────────────────────────┴────────────────────┴────────────────────────────────┴───────┘

*   --mode 选项

华为云支持 token 和 AK/SK 两种认证模式，默认推荐使用 AK/SK。用户也可以显示指定命令使用哪一种认证模式：

    
    示例7.5：
    $ hcloud ecs NovaListAvailabilityZones --mode=token


*   --profile 选项

华为云命令行支持多配置项，用户可将常用的信息保存到配置项中，不用每次运行命令都显示一个一个的指定。如下：

    示例7.6：
    $ hcloud ecs ListFlavors --profile=aoding
    
*   --debug 选项

华为云cli 支持 debug 模式，在debug模式下会打印API调用关键信息，例如：

    示例7.7：
    $ hcloud vpc ListVpcs --debug
    [debug info] 2020/05/28 16:06:17 cliname=hcloud.exe
    ......
    [debug info] 2020/05/28 16:06:18 endpoint: vpc.br-iaas-odin1.ulanqab.huawei.com
    [debug info] 2020/05/28 16:06:18 url: https://vpc.br-iaas-odin1.ulanqab.huawei.com/v1/05996fc0XXXXXXXXf1dc01fdc8b7b20/vpcs
    {
      "vpcs": []
    }


*   --jsonInput 选项

华为云命令行除了支持参数输入，也可以支持json的输入，如果输入参数过多，可选择以文件的形式输入参数：


    示例7.8：
    $ hcloud cci createService --jsonInput=D:\\HCLI\\workspace\\work\\HWCLI\\createService.json --profile=cci
    {
        "kind": "Service",
        "apiVersion": "v1",
        "metadata": {
            "name": "deployment-cli-test",
            "namespace": "namespace-cli-test",
            "selfLink": "/api/v1/namespaces/namespace-cli-test/services/deployment-cli-test",
            "uid": "7ac138f1-3770-XXXX-XXXX-f41d6bbc0d23",
            "resourceVersion": "787863283",
            "creationTimestamp": "2020-01-15T08:24:42Z",
            "labels": {
                "app": "deployment-cli-test",
                "tenant.kubernetes.io/domain-id": "0680ecf13f********efc008f53af900",
                "tenant.kubernetes.io/project-id": "0680f28b9********f51c008da81953b"
            },
            "annotations": {
                "kubernetes.io/elb.id": "a9f844be-79f3-XXXX-XXXX-800e67cbd6fb",
                "kubernetes.io/elb.ip": "192.168.1.X",
                "tenant.kubernetes.io/domain-id": "0680ecf13f********efc008f53af900",
                "tenant.kubernetes.io/project-id": "0680f28b9********f51c008da81953b"
            }
        },
        "spec": {
            "ports": [
                {
                    "name": "service0",
                    "protocol": "TCP",
                    "port": "XXXX",
                    "targetPort": 8080,
                    "nodePort": "XXXX"
                }
            ],
            "selector": {
                "app": "deployment-cli-test"
            },
            "clusterIP": "10.X.X.X",
            "type": "LoadBalancer",
            "sessionAffinity": "None",
            "externalTrafficPolicy": "Cluster"
        },
        "status": {
            "loadBalancer": {}
        }
    }


json文本的参数输入格式如下，根据参数在请求中的位置形成json格式参数，参数位置有path、query、body、header，如果没有可以省略，如下：


    示例7.9：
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
                    "kubernetes.io/elb.id": "a9f844be-79f3-XXXX-XXXX-800e67cbd6fb",
                    "kubernetes.io/elb.ip": "192.168.1.X"
                }
            },
            "spec": {
                "selector": {
                    "app": "deployment-cli-test"
                },
                "ports": [
                    {
                        "name": "service0",
                        "targetPort": 8080,
                        "port": "XXXX",
                        "protocol": "TCP"
                    }
                ],
                "type": "LoadBalancer"
            }
        }
    }
        
 
## <span id = "无配置使用">无配置使用</span>
华为云命令行除了可以使用配置文件进行openAPI的远程调用之外，同时也提供了无配置的操作方式，用户可以通过AK/SK或者用户名密码的方式直接进行openAPI的远程调用：

* AK/SK方式
    用户可以直接输入 AK/SK 进行openAPI的远程调用：


    示例8.1： 
    $ hcloud ecs NovaListAvailabilityZones --region=cn-north-1 --access-key=XXX  --secret-key=XXX


* 用户名密码方式
    用户可以直接输入iam 用户名、密码、域账号、项目id：


    示例8.2： 
    $ hcloud ecs NovaListAvailabilityZones --region=cn-north-1 --username=user --password=password --domain=domain_name --project-id=123
    
 注： 其中项目id是非必选的，如果调用的openAPI可以不指定项目id，则用户可以省略 --project-id 参数。
    