# ListAddonTemplates

获取插件模板列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/addontemplates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --addon_template_name
    optional    string    query    插件模板名称
  --base_update_addon_version
    optional    string    query    插件的最低版本
  --cluster_id
    optional    string    query    集群id
  --newest
    optional    string    query    是否获取集群内创建的最新状态
  --version
    optional    string    query    插件包版本号
```

## 请求示例

1. 执行 `hcloud UCS ListAddonTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ListAddonTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "addon_template_name": "value",
    "base_update_addon_version": "value",
    "cluster_id": "value",
    "newest": "value",
    "version": "value"
  }
}
```

```bash
hcloud UCS ListAddonTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型
  apiVersion
    string    API版本
  items.[N].kind
    string    API类型
  items.[N].apiVersion
    string    API版本
  items.[N].metadata.uid
    string    唯一标识符
  items.[N].metadata.name
    string    对象的名称
  items.[N].metadata.labels.{*}
    string    对象的标签
  items.[N].metadata.annotations.{*}
    string    对象的注解
  items.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].spec.type
    string    插件的安装类型，支持helm安装或static安装
  items.[N].spec.require
    boolean    该插件是否为必装
  items.[N].spec.labels.[N]
    array<string>    插件的标签列表
  items.[N].spec.logoURL
    string    Logo链接
  items.[N].spec.readmeURL
    string    README文档链接
  items.[N].spec.description
    string    描述信息
  items.[N].spec.versions.[N].id
    string    插件包版本id
  items.[N].spec.versions.[N].version
    string    插件版本信息
  items.[N].spec.versions.[N].input.{*}
    object    输入
  items.[N].spec.versions.[N].stable
    boolean    是否为稳定版本
  items.[N].spec.versions.[N].translate.{*}
    object    供界面使用的翻译信息
  items.[N].spec.versions.[N].supportVersions.[N].category
    string    支持的集群类型
  items.[N].spec.versions.[N].supportVersions.[N].clusterType
    string    支持的集群类型（BareMetal，VirtualMachine，windows等）
  items.[N].spec.versions.[N].supportVersions.[N].clusterVersion.[N]
    array<string>    支持的集群版本，支持正则表达式，如".*"匹配所有集群版本
  items.[N].spec.versions.[N].creationTimestamp
    string    记录创建时间
  items.[N].spec.versions.[N].updateTimestamp
    string    记录更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Addon",
      "metadata": {
        "creationTimestamp": "2021-06-07T03:08:19Z",
        "name": "swr-kritis",
        "uid": "swr-kritis",
        "updateTimestamp": "2021-07-22T06:12:30Z"
      },
      "spec": {
        "description": "A component",
        "labels": [
          "Maintenance"
        ],
        "type": "helm",
        "versions": [
          {
            "creationTimestamp": "2021-06-08T14:02:02Z",
            "input": {
              "basic": {
                "image_version": "1.0.1",
                "platform": "linux-amd64",
                "swr_addr": "100.79.1.215:20202",
                "swr_user": "hwofficial"
              },
              "parameters": {
                "custom": {
                  "kms": {
                    "key_id": "291bb3b7-c57f-45fb-8690-66f68a06de58,291bb3b7-c57f-45fb-8690-66f68a06de58"
                  },
                  "verify_images": "niuwz2-asm4a4-cer.swr.myhuaweicloud.com/test/*:*,niuwz2-asm4a4-cer.swr.myhuaweicloud.com/test2/*:*"
                },
                "flavor1": {
                  "description": "Has only one instance",
                  "name": "Single",
                  "replicas": 1,
                  "resources": [
                    {
                      "limitsCpu": "2000m",
                      "limitsMem": "256Mi",
                      "name": "swr-kritis",
                      "requestsCpu": "200m",
                      "requestsMem": "64Mi"
                    }
                  ]
                }
              }
            },
            "stable": true,
            "supportVersions": [
              {
                "clusterType": "VirtualMachine",
                "clusterVersion": [
                  "v1.(15|17|19).*"
                ]
              },
              {
                "clusterType": "ARM64",
                "clusterVersion": [
                  "v1.(15).*"
                ]
              }
            ],
            "translate": {
              "en_US": {
                "addon": {
                  "changeLog": "add kritis",
                  "description": "kritis plugin, signature"
                },
                "description": {
                  "Parameters.custom.kms.keyid": "kms of key id, 291bb3b7-c57f-45fb-8690-66f68a06de58,391aa321-az72-3fab-4680-12f58c1645g6",
                  "Parameters.custom.verifyimages": "verify signature of the blacklist, test-asm4a4-cer.swr.myhuaweicloud.com/test/*:*,test-asm4a4-cer.swr.myhuaweicloud.com/test2/*:*"
                }
              },
              "zh_CN": {
                "addon": {
                  "changeLog": "新增kritis",
                  "description": "kritis插件，验签机制"
                },
                "description": {
                  "Parameters.custom.kms.keyid.d": "kms签名的秘钥ID，格式：291bb3b7-c57f-45fb-8690-66f68a06de58,391aa321-az72-3fab-4680-12f58c1645g6",
                  "Parameters.custom.verifyimages": "需要验签的黑名单，格式：test-asm4a4-cer.swr.myhuaweicloud.com/test/*:*,test-asm4a4-cer.swr.myhuaweicloud.com/test2/*:*"
                }
              }
            },
            "updateTimestamp": "2021-06-09T12:29:07Z",
            "version": "1.0.1"
          }
        ]
      }
    }
  ],
  "kind": "Addon"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
