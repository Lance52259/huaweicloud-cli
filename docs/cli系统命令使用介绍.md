# 华为云命令行系统命令使用说明

## 简介
华为云命令行工具提供丰富的产品和API集成能力，支持已上线华为云产品和API，与API一致的命令名和参数格式，支持自动升级保持与云服务开放API同步。

华为云命令行工具提供了以下系统级命令: [使用华为云命令行](#使用华为云命令行)、[配置管理](#配置管理)、[工具版本查询](#工具版本查询)、[自动更新](#自动更新)、[缓存清理](#缓存清理)、[帮助命令](#帮助命令)，另附[华为云命令行支持的选项](#华为云命令行支持的选项)，[无配置使用方式](#无配置使用)。下面将分别介绍。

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

### 鉴权信息配置        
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

### 命令自动补全功能

1、命令自动补全功能的控制，目前支持bash自动补全

  命令自动补全功能开启：
    
    示例1.4：
     $ hcloud  auto-complete on
     
  命令自动补全功能关闭：
  
     示例1.5：
     $ hcloud  auto-complete off
    
2、命令自动补全功能使用示例  
   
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
     你可能是需要如下操作:
     
       GetAllMyBucket  GetObject     
     
     运行`hcloud OBS <operation> --help`获取更多的关于operation的使用帮助
    
  命令自动补全华为云支持的参数级命令：
 
    示例1.9：
    $ hcloud iam KeystoneUpdateMapping --
      --id                                           --mapping.rules.[N].remote.[N].any_one_of.[N]  --mapping.rules.[N].remote.[N].type            
      --mapping.rules.[N].local.[N].{*}.name         --mapping.rules.[N].remote.[N].not_any_of.[N]  --region 
    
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
    Access Key [required]: ******
    Secret Key [required]: ******
    Region Name: cn-north-4

### <span id = "配置项增加或修改">配置项增加或修改</span>

配置项增加和修改的命令相同的，区别在于，如果指定的配置项存在则进行修改，不存在则创建一个新的配置项，同时指定的参数也会生效：

*   修改配置项projectId

华为云大部分操作都需要指定项目id，用户可以登录华为云[获取项目id](https://support.huaweicloud.com/cph_faq/cph_faq_0004.html)。

    示例2.2.1：
    $ hcloud configure set --cli-profile=test01 --cli-project-id=06057682********4588f135
    
*   修改配置项认证模式：

    用户可以登录华为云[获取token](https://support.huaweicloud.com/api-iam/iam_30_0001.html#iam_30_0001__zh-cn_topic_0221482476_response_Rs31TokenCatalogArritemEndpointsArritem)。


    示例2.2.2：
    $ hcloud configure set --cli-profile=test01 --cli-mode=token --cli-region=br-iaas-odin1 --cli-project-id=06057682********4588f135 --cli-x-auth-token=******

    
*   修改配置项region：


    示例2.2.3：
    $ hcloud configure set --cli-profile=test01 --cli-region=cn-north-4
    
    
*   修改AKSK：

    AK 和SK 必须一起修改。


    示例2.2.5：
    $ hcloud configure set --cli-profile=test01 --cli-access-key=****** --cli-secret-key=******
    
注: 配置项可以一次修改多个，例如同时修改 project 和 region，命令如下： 

    示例2.2.6：
    $ hcloud configure set --cli-profile=test01 --cli-project-id=06057682********4588f135 --cli-region=cn-north-4

### <span id = "配置项列表查询">配置项列表查询</span>

华为云命令行支持多配置文件，通过 list 命令列出所有配置文件，支持 table 格式和 json 格式输出，默认为 json 格式： 
    
    示例2.3.1：
    $ hcloud configure list 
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
table 格式需要指定 --output-rows 参数：
    
    示例2.3.2：
    $ hcloud configure list --cli-output-rows=profiles
    +---+-------+-------+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+
    |NO.|Securit|Expires|Region |DomainI|ReadTim| Name  |Mode|AccessK|SkipSec|RetryCo|Connect|SecretA|XAuthTo|Project|
    |   |yToken |  At   |       |   d   | eout  |       |    | eyId  |ureVeri|  unt  |Timeout|ccessKe|  ken  |  Id   |
    |   |       |       |       |       |       |       |    |       |  fy   |       |       |   y   |       |       |
    +---+-------+-------+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+
    | 1 |       |       |cn-nort|       |  10   |default|AKSK|TES****| false |   0   |   5   | ****  |       |060****|
    |   |       |       |  h-4  |       |       |       |    |  TAK  |       |       |       |       |       |*******|
    |   |       |       |       |       |       |       |    |       |       |       |       |       |       |*******|
    |   |       |       |       |       |       |       |    |       |       |       |       |       |       |*******|
    |   |       |       |       |       |       |       |    |       |       |       |       |       |       | *135  |
    +---+-------+-------+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+
    | 2 |       |       |cn-nort|       |  10   |   ul  |AKSK|TES****| false |   0   |   5   | ****  |       |060****|
    |   |       |       |  h-4  |       |       |       |    |  TAK  |       |       |       |       |       |*******|
    |   |       |       |       |       |       |       |    |       |       |       |       |       |       |*******|
    |   |       |       |       |       |       |       |    |       |       |       |       |       |       |*******|
    |   |       |       |       |       |       |       |    |       |       |       |       |       |       | *135  |
    +---+-------+-------+-------+-------+-------+-------+----+-------+-------+-------+-------+-------+-------+-------+

### <span id = "配置项查看">配置项查看</span>

查看单个配置文件，通过 --cli-profile 选项指定想查看的配置项名称，支持 table 格式和 json 格式输出，默认为 json 格式：
 
    示例2.4.1：
    $ hcloud configure show --cli-profile=test01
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
          "skipSecureVerify": "true",
          "readTimeout": 10,
          "connectTimeout": 5,
          "retryCount": 0
        }
        
 table 格式 需要指定 --output-rows和--output-cols参数：  
  
      示例2.4.2：
      $ hcloud configure show --cli-profile=test01 --cli-output-cols=name,mode,projectId
        +---+------+----+--------------------------------+
        |NO.| Name |Mode|           ProjectId            |
        +---+------+----+--------------------------------+
        | 1 |test01|AKSK|     06057682********4588f135   |
        +---+------+----+--------------------------------+


### <span id = "配置项删除">配置项删除</span>

    示例2.5：
    $ hcloud configure delete --cli-profile=test

 ## <span id = "工具版本查询">工具版本查询</span>
 
 华为云命令行提供了 hcloud version 来查询其版本： 
 
     示例3.1：
     $ hcloud version
     当前版本:2.4.5

## <span id = "自动更新">自动更新</span>

华为云命令行支持本地自动更新，运行更新命令可以获取最新的cli版本，自动升级。升级命令如下： 
 
    示例4.1：
    $ hcloud update
    HCloud CLI将升级到最新版本,请您确认是否继续(y/N): y
    升级成功


## <span id = "缓存清理">缓存清理</span>

华为云命令行会缓存api调用过程中产生的元数据信息，放置到当前用户的home目录中的 .hcloud 子目录下。
用户可以通过如下命令进行缓存的清理：

    示例5.1：
    $ hcloud meta --clear
    缓存清理成功


 ## <span id = "帮助命令">帮助命令</span>
 
 系统帮助命令提供了华为云命令行的使用方法以及支持的服务。运行以下命令可查看系统帮助： 
 
 获取华为云支持的服务列表、使用方式，命令如下：
 
    示例7.1：
    $ hcloud --help
    
 获取指定服务的信息，命令如下：
 
    $ hcloud <service> --help 
    例如: 获取 ecs 服务的API信息：
    示例7.2： 
    $ hcloud ecs --help
    
 获取指定服务API的信息，命令如下：
 
    $ hcloud <service> <operator> --help
    例如: 获取 ecs 服务 CreateServers 的信息：
    示例7.3：
    hcloud ecs CreateServers --help

## <span id = "华为云命令行支持的选项">华为云命令行支持的选项</span>

华为云命令行的命令执行是基于默认配置文件的，用户第一次使用需要配置一些常用参数，这些参数以配置文件的形式保存在本地。同时华为云命令行也支持在具体命令执行的时候指定一个或者多个配置参数，这些参数值会覆盖在配置文件中的参数值。

*   --cli-region 选项

华为云命令行除了可以从配置文件读取region信息外，还可以显示指定操作的region 信息，如：

    示例8.1：
    $ hcloud dcs ListAvailableZones --cli-region==ap-southeast-1

*   --cli-project 选项

华为云命令行除了可以从配置文件读取project信息外，还可以显示地指定操作的project信息，如：

    示例8.2：
    $ hcloud ecs ShowServer --server_id=0439ce2d-2974********e3a33ca9a5f7  --cli-project-id=06057682********4588f135

*   --cli-output 选项

华为云服务的 response 默认会返回 json 格式的数据，有些信息除了冗余显示，还不方便阅读。因此，华为云命令行工具提供了不同的显示格式。
主要有简化版 json 格式和自定义 table 格式，如下：
json 格式输出：

    示例8.3：
    $ hcloud OBS GetAllMyBucket --cli-region="cn-north-4"
    {
        "ListAllMyBucketsResult": {
            "-xmlns": "http://obs.myhwclouds.com/doc/2015-06-30/",
            "Owner": {
                "ID": "088bdbf***********53c01a8cc3d640"
            },
            "Buckets": {
                "Bucket": [
                    {
                        "CreationDate": "2020-06-09T04:33:43.531Z",
                        "Location": "cn-north-4",
                        "Name": "012"
                    },
                    {
                        "Name": "abh",
                        "CreationDate": "2020-06-08T09:50:40.351Z",
                        "Location": "cn-north-4"
                    },
                    {
                        "CreationDate": "2020-06-08T09:57:05.390Z",
                        "Location": "cn-north-4",
                        "Name": "amber"
                    }
                ]
            }
        }
    }
自定义 table 格式输出：
    
    注：cli-output-rows指定表格行在json结果中的数据来源 ，cli-output-cols指定表格的列名，需要与json数据中的字段相对应。
    
    示例8.4.1：打印数组：cli-output-rows指定到数组层级，cli-output-cols指定自定义展示的列（不指定时展示全部列）
     $ hcloud OBS GetAllMyBucket --cli-region=cn-north-4 --cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket
       +---+-----+------------------------+----------+
       |NO.|Name |      CreationDate      | Location |
       +---+-----+------------------------+----------+
       | 1 | 012 |2020-06-09T04:33:43.531Z|cn-north-4|
       +---+-----+------------------------+----------+
       | 2 | abh |2020-06-08T09:50:40.351Z|cn-north-4|
       +---+-----+------------------------+----------+
       | 3 |amber|2020-06-08T09:57:05.390Z|cn-north-4|
       +---+-----+------------------------+----------+

    示例8.4.2：打印数组：cli-output-rows指定到数组的某几个元素，cli-output-cols指定自定义展示的列（不指定时展示全部列）
     $ hcloud OBS GetAllMyBucket --cli-region=cn-north-4 --cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket[0:2] --cli-output-cols=CreationDate,Name
        +---+------------------------+-----+
        |NO.|      CreationDate      |Name |
        +---+------------------------+-----+
        | 1 |2020-06-09T04:33:43.531Z| 012 |
        +---+------------------------+-----+
        | 2 |2020-06-08T09:57:05.390Z|amber|
        +---+------------------------+-----+
        
     示例8.4.3：打印 Map：cli-output-rows指定到 Map 层级，必须用cli-output-cols指定自定义展示的列
      $ hcloud vpc ListVpcs --cli-output-rows="vpcs[2]"  --cli-output-cols="id,name" 
        +---+------------------------------------+-----------+
        |No.|                 Id                 |   Name    |
        +---+------------------------------------+-----------+
        | 1 |dea077a2-2454***********4bcf29bbc04f|vpc-default|
        +---+------------------------------------+-----------+
        
      示例8.4.4：取消行号打印 ：指定--cli-output-num=false
       $ hcloud OBS GetAllMyBucket --cli-region=cn-north-4 --cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket --cli-output-num=false
        +----------+-----+------------------------+
        | Location |Name |      CreationDate      |
        +----------+-----+------------------------+
        |cn-north-4| 012 |2020-06-09T04:33:43.531Z|
        +----------+-----+------------------------+
        |cn-north-4| abh |2020-06-08T09:50:40.351Z|
        +----------+-----+------------------------+
        |cn-north-4|amber|2020-06-08T09:57:05.390Z|
        +----------+-----+------------------------+
       
*   --cli-mode 选项

华为云支持 token 和 AKSK 两种认证模式，默认推荐使用 AKSK。用户也可以显示指定命令使用哪一种认证模式：

    
    示例8.5：
    $ hcloud dcs ListAvailableZones --cli-mode=token


*   --cli-profile 选项

华为云命令行支持多配置项，用户可将常用的信息保存到配置项中，不用每次运行命令都显示一个一个的指定。如下：

    示例8.6：
    $ hcloud ecs ListFlavors --cli-profile=test01
    
*   --debug 选项

华为云cli 支持 debug 模式，在debug模式下会打印API调用关键信息，例如：

    示例8.7：
    $ hcloud vpc ListVpcs --debug
    [debug info] 2020/05/28 16:06:17 cliname=hcloud.exe
    ......
    [debug info] 2020/05/28 16:06:18 endpoint: vpc.br-iaas-odin1.ulanqab.huawei.com
    [debug info] 2020/05/28 16:06:18 url: https://vpc.br-iaas-odin1.ulanqab.huawei.com/v1/05996fc0******f1dc01fdc8b7b20/vpcs
    {
      "vpcs": []
    }


*   --cli-jsonInput 选项

华为云命令行除了支持参数输入，也可以支持json的输入，如果输入参数过多，可选择以文件的形式输入参数：


    示例8.8：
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


    示例8.9：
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
        
 
## <span id = "无配置使用">无配置使用方式</span>
华为云命令行除了可以使用配置文件进行华为云服务API的远程调用之外，同时也提供了无配置的操作方式，用户可以通过AK/SK或者用户名密码的方式直接进行华为云服务API的远程调用：

* 访问密钥（永久AK/SK）方式
    用户可以在命令中直接输入永久AK/SK调用云服务API：


    示例9.1： 
    $ hcloud dcs ListAvailableZones --cli-region=cn-north-4 --cli-access-key=******  --cli-secret-key=******


* 用户名密码方式
    用户可以在命令中直接输入IAM用户名（cli-username）、IAM用户密码（cli-password）、IAM用户所属[账号名](https://support.huaweicloud.com/usermanual-hcli/hcli_09_002.html)（cli-domain）调用云服务API：


    示例9.2： 
    $ hcloud dcs ListAvailableZones --cli-region=cn-north-4 --cli-username=****** --cli-password=****** --cli-domain=****** --cli-project-id=06057682********4588f135
    
 注： 其中项目id是非必选的，如果调用的华为云服务API可以不指定项目id，则用户可以省略 --cli-project-id 参数。为保证账号安全，防止密码外泄，当您使用此方式调用云服务API时，建议在命令中[使用custom参数传入用户名密码](https://support.huaweicloud.com/usermanual-hcli/hcli_03_003_02.html)。
 
* 临时安全凭证（临时AK/SK和SecurityToken）方式
    用户可以在命令中直接输入临时AK/SK和SecurityToken调用云服务API：
    
    
    示例9.3： 
    $ hcloud DCS ListAvailableZones --cli-region=cn-north-4 --cli-access-key=5FSU************607T --cli-secret-key=VoyjgLh**************************qRc8pSq --cli-security-token=******

* 访问令牌（X-Auth-Token）方式
    用户可以在命令中直接输入X-Auth-Token调用云服务API：
    
    
    示例9.4： 
    $ hcloud DCS ListInstances --cli-region=cn-north-4 --cli-x-auth-token=******
    
* 委托给弹性云（ECS）服务器方式
    如果您需要在弹性云（ECS）服务器中使用华为云CLI，您可以在IAM对该弹性云服务器进行云服务委托授权，并在相应的弹性云服务器的详情页面“管理信息 > 委托”栏目中添加委托。建立委托后，在ECS服务器中使用华为云CLI时，若用户未添加配置项，CLI会自动获取临时的AK/SK和SecurityToken用于认证。
    
    详细操作请参考[委托其他云服务管理资源](https://support.huaweicloud.com/usermanual-iam/iam_06_0004.html)。