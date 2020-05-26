# 华为云命令行系统命令使用说明

## 简介

华为云命令行工具提供了6个系统级命令：配置管理、自动更新、缓存清理、历史命令查询、查询命令行工具版本、帮助命令。下面将分别介绍。

## 使用华为云命令行

华为云命令格式如下：

    hcloud [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]
例如：

    $ hcloud ecs NovaListAvailabilityZones
    $ hcloud ecs GetFlavors --profile=aoding
    $ hcloud ecs ShowServer --server_id=0439ce2d-2974-XXXX-XXXX-e3a33ca9a5f7 --output=table

## 配置管理
在使用华为云命令行之前，用户需要注册华为云账号，配置管理华为云资源所需的认证信息、region等。
系统配置命令包含系统初始化、配置文件的增删改查等, 具体如下表：

|  系统命令   | 功能简介  |
|  ----  | ----  |
| hcloud configure init | 系统初始化 |
| hcloud configure set  | 配置项增加或修改 |
| hcloud configure list | 配置项列表查询 |
| hcloud configure show | 配置项查看 |
| hcloud configure delete  | 配置项删除 |


### 系统初始化

初次使用CLI需要进行初始化，配置默认的信息，例如AK/SK 、常用region、默认输出格式等。
华为云命令行默认采用AK/SK的认证方式， region和output都有默认值，可以不输入，AK和SK必须输入。用户可登录华为云[获取AK/SK](https://support.huaweicloud.com/iam_faq/iam_01_0618.html)。

    $ hcloud configure init
    Access Key[]: JCM2B*******SIWM
    Secret Key[]: FAHkrXm3***********NmXjj5GnCkeqRI
    Default Region Name[cn-north-1]: cn-north-1
    Default Output Format [json]: json

### 配置项增加或修改

配置项增加和修改的命令相同的，区别在于，如果指定的配置项存在则进行修改，不存在则创建一个新的配置项，同时指定的参数也会生效

*   修改配置项projectId

华为云大部分操作都需要指定项目id，用户可以登录华为云[获取项目id](https://support.huaweicloud.com/devg-sdk/zh-cn_topic_0070637164.html)

    $ hcloud configure set --profile=aoding --project-id=068119467**********dc01f0af89d2e
*   修改配置项认证模式


    $ hcloud configure set --profile=aoding --mode=token
*   修改配置项region


    $ hcloud configure set --profile=aoding --region=cn-north-1
*   修改配置项输出格式


    $ hcloud configure set --profile=aoding --output=table
*   修改AKSK

AK 和SK 必须一起修改

    $ hcloud configure set --profile=aoding --access-key=ASDHKFI --secret-key=HUIGHIGasdfhkoihsdfGHIH
注：配置项可以一次修改多个，例如同时修改 project  和 region， 命令如下

    $ hcloud configure set --profile=aoding --project-id=068119467**********dc01f0af89d2e --region=cn-north-1

### 配置项列表查询

华为云命令行支持多配置文件，通过list命令列出所有配置文件，支持table格式和json格式输出，默认为table格式
    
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

json 格式 需要指定 --output参数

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

### 配置项查看

查看单个配置文件， 通过--profile选项指定想查看的配置项名称,支持table格式和json格式输出，默认为table格式
    
    $ hcloud configure show --profile=aoding
      name           :  aoding
      mode           :  AKSK
      accessKeyId    :  H9NNF*******G65MXW
      secretAccessKey:  Mls73E****************************TZOe58
      region         :  cn-north-1
      projectId      :  0605768**********0134588f135
      output         :  json

json 格式 需要指定 --output 参数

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

### 配置项删除

    $ hcloud configure delete --profile=test


## 缓存清理

华为云命令行会缓存api调用过程中产生的元数据信息，放置到当前用户的home目录中的.hcloud子目录下。
用户可以通过如下命令进行缓存的清理:

    $ hcloud meta --clear

## 自动更新

华为云命令行支持本地自动更新， 运行更新命令可以获取最新的cli版本，自动升级。 升级命令如下：
 
    $ hcloud update


## 历史命令查询

华为云命令行提供了历史命令记录查询功能，便于用户回溯历史命令执行情况，用户可运行hcloud history查询历史命令

    $ hcloud  history
    2020-01-02 14:28:15.720    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success
    2020-01-02 14:47:37.019    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success
    2020-01-02 15:18:30.812    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success
    2020-01-02 15:30:55.770    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    failed
    2020-01-02 15:36:58.783    hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table    success

 华为云命令行工具会记录已经执行的服务命令信息，包括时间、具体命令、执行结果等三个基本信息
 
 ## 查询命令行工具版本
 
 华为云命令行提供了 hcloud version 来查询其版本
 
     $ hcloud version
     1.0.1

 ## 帮助命令
 
 系统帮助命令提供了华为云命令行的使用方法以及支持的服务。运行以下命令可查看系统帮助
 
*       $ hcloud --help: 获取华为云支持的服务列表、使用方式
*       $hcloud service --help: 获取指定服务的API信息
    例如 获取 ecs服务的API信息 hcloud ecs --help
*       $ hcloud service operator --help 获取指定服务API的信息
    例如 获取ecs服务CreateServers的信息： hcloud ecs CreateServers --help

## 华为云命令行支持的选项

华为云命令行的命令执行是基于默认配置文件的， 用户第一次使用需要配置一些常用参数，这些参数以配置文件的形式保存在本地。同时华为云命令行也支持在具体命令
执行的时候指定一个或者多个配置参数，这些参数值会覆盖在配置文件中的参数值。

*   --region 选项

华为云命令行除了可以从配置文件读取region信息外，还可以显示指定操作的region 信息，如：

    $ hcloud ecs NovaListAvailabilityZones --region==ap-southeast-1

*   --project 选项

华为云命令行除了可以从配置文件读取project信息外，还可以显示指定操作的project信息，如：

    $ hcloud ecs ShowServer --server_id=0439ce2d-2974-4e12-9699-e3a33ca9a5f7  --project-id=068119467e098987sdf2dc01f0af89d2e

*   --output 选项

华为云服务的response默认会返回json格式的数据，有些信息除了冗余显示，还不方便阅读。因此，华为云命令行工具提供了不同的显示格式。
主要有简化版json格式和table格式，如下：

    $ hcloud ecs ListServersDetails --page=1 --profile=aoding 
    {
      "count": "2",
      "servers": [
            {
              "index": 0,
              "id": "dedb8886-af1d-XXXX-XXXX-ce22bc73966d",
              "name": "ecs-li",
              "addresses":"192.168.0.204",
              "status": "ACTIVE"
            }
            ,
            {
              "index": 1,
              "id": "cc63706a-a5d9-XXXX-XXXX-1586c4b2bd42",
              "name": "hcloudTest4",
              "addresses":"192.168.0.182",
              "status": "ACTIVE"
            }
      ]
    }
table 格式输出：


    $ hcloud ecs ListServersDetails --page=1 --profile=aoding --output=table
    ┌─────┬────────────────────────────────────┬────────────────────┬────────────────────────────────┬───────┐
    │Index│                 Id                 │        Name        │           Addresses            │Status │
    ├─────┼────────────────────────────────────┼────────────────────┼────────────────────────────────┼───────┤
    │1    │dedb8886-af1d-XXXX-XXXX-ce22bc73966d│ecs-li              │192.168.0.204                   │ACTIVE │
    ├ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┼ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─┼─ ─ ─ ─┤
    │2    │cc63706a-a5d9-XXXX-XXXX-1586c4b2bd42│hcloudTest4         │192.168.0.182                   │ACTIVE │
    └─────┴────────────────────────────────────┴────────────────────┴────────────────────────────────┴───────┘

*   --mode 选项
华为云支持token和AK/SK两种认证模式，默认推荐使用AK/SK。用户也可以显示指定命令使用哪一种认证模式


    $ hcloud ecs NovaListAvailabilityZones --mode=token


*   --profile 选项

华为云命令行支持多配置项，用户可将常用的信息保存到配置项中，不用每次运行命令都显示一个一个的指定。如下：

    $ hcloud ecs GetFlavors --profile=aoding
    
*   --debug 选项

华为云cli 支持 debug 模式，在debug模式下会打印API调用关键信息，例如

    $ hcloud ecs GetFlavors --debug
    [debug info] 2020/02/28 18:44:42 endpoint: vpc.ap-southeast-1.myhwclouds.com
    [debug info] 2020/02/28 18:44:42 url: https://vpc.ap-southeast-1.myhwclouds.com/v1/068119467eXXXX22f2dc01f0af89d2e/vpcs
    {
      "vpcs": [
        {
          "id": "9cfd83fc-XXXX-4937-b943-ba8bdf910c0f",
          "name": "vpc-4720",
          "description": "",
          "cidr": "192.168.0.0/16",
          "status": "OK",
          "routes": [],
          "enterprise_project_id": "0"
        }
      ]
    }


*   --jsonInput 选项
华为云命令行除了支持参数输入，也可以支持json的输入，如果输入参数过多，可选择以文件的形式输入参数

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
                "port": XXXX,
                "targetPort": 8080,
                "nodePort": XXXX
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

json文本的参数输入格式如下，根据参数在请求中的位置形成json格式参数，参数位置有path、query、body、header，如果没有可以省略，如下

        {
          "path":
          {
            "namespace": "namespace-cli-test"
          },
          "body":
          {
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
                        "port": XXXX,
                        "protocol": "TCP"
                    }
                ],
                "type": "LoadBalancer"
            }
          }
        }
        
 
## 无配置使用
华为云命令行除了可以使用配置文件进行openAPI的远程调用之外， 同时也提供了无配置的操作方式，用户可以通过AK/SK或者用户名密码的
方式直接进行openAPI的远程调用

* AK/SK方式
    用户可以直接输入 ak/sk 进行openAPI的远程调用
    
    $ hcloud ecs NovaListAvailabilityZones --region=cn-north-1 --access-key=XXX  --secret-key=XXX


* 用户名密码方式
    用户可以直接输入iam 用户名、密码、域账号、项目id
    
    $ hcloud ecs NovaListAvailabilityZones --region=cn-north-1 --username=user --password=password --domain=domain_name --project-id=123
    
    注： 其中项目id是非必选的， 如果调用的openAPI可以不指定项目id,可则用户可以省略--project-id参数
    