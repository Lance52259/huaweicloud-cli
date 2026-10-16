# RegisterComponentInfo

部件相关信息注册。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/unify-cert/components`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certs.[N].certFormat
    required    string    body    证书格式
  --certs.[N].certName
    required    string    body    证书名称,即场景名称
  --certs.[N].certType
    required    integer    body    证书类型
  --certs.[N].keyAlgorithm
    required    string    body    生成密钥对的算法
  --certs.[N].serviceName
    required    string    body    所属部件名称
  --region
    required    string    body    所属区域名称
  --serviceName
    required    string    body    部件名称
  --certs.[N].belongCAId
    optional    integer    body    所属CA的ID
  --certs.[N].belongCAName
    optional    string    body    所属CA的Name
  --certs.[N].caType
    optional    integer    body    证书类型： 0：国际证书， 1：国密证书, 默认为0。
  --certs.[N].certAlias
    optional    string    body    证书别名
  --certs.[N].certAliasEn
    optional    string    body    证书别名
  --certs.[N].certChain
    optional    string    body    证书链
  --certs.[N].certContent
    optional    string    body    证书内容
  --certs.[N].certId
    optional    integer    body    证书ID
  --certs.[N].certIdSop
    optional    string    body    属于平台的证书ID
  --certs.[N].certInstanceId
    optional    string    body    证书Id uuid
  --certs.[N].certUsage
    optional    string    body    SIGNATURE: 商密签名证书, ENCRYPTION: 商密加密证书, COMMON: 国际证书， 默认国际证书
  --certs.[N].clusterId
    optional    string    body    cdk 集群空间
  --certs.[N].componentDescribe
    optional    string    body    部件描述
  --certs.[N].dependCertFormat
    optional    string    body    客户端所属的服务端证书格式
  --certs.[N].dependCertId
    optional    integer    body    客户端所属的服务端证书ID
  --certs.[N].dependCertName
    optional    string    body    客户端所属的服务端证书名称
  --certs.[N].dependComponentId
    optional    integer    body    客户端所属的服务端部件ID
  --certs.[N].dependServiceName
    optional    string    body    客户端所属的服务端部件名称
  --certs.[N].dependType
    optional    string    body    依赖类型
  --certs.[N].description
    optional    string    body    证书描述
  --certs.[N].domains.[N]
    optional    array<string>    body    -
  --certs.[N].extendMap.{*}
    optional    string    body    扩展接口
  --certs.[N].interlockCertList.[N].interlockCertName
    optional    string    body    联动证书名称
  --certs.[N].interlockCertList.[N].interlockServiceName
    optional    string    body    联动部件名称
  --certs.[N].interlockCertStrings
    optional    string    body    联动证书链
  --certs.[N].keySize
    optional    integer    body    生成密钥对的长度
  --certs.[N].microServiceName
    optional    string    body    所属服务名称
  --certs.[N].namespace
    optional    string    body    cdk 命名空间
  --certs.[N].notAfter
    optional    string    body    证书的截止时间
  --certs.[N].notBefore
    optional    string    body    证书起始时间
  --certs.[N].prefabricateCert
    optional    boolean    body    是否是预制证书
  --certs.[N].priKey
    optional    string    body    私钥
  --certs.[N].regionId
    optional    integer    body    区域ID
  --certs.[N].regionName
    optional    string    body    区域名称
  --certs.[N].relatedComponents.[N]
    optional    array<string>    body    关联的客户端部件
  --certs.[N].secretName
    optional    string    body    cdk证书 秘钥名称
  --certs.[N].serviceId
    optional    integer    body    所属部件ID
  --certs.[N].smCertList.[N]
    optional    array<string>    body    国密双证书
  --certs.[N].strExtentions
    optional    string    body    扩展项
  --certs.[N].subjectName
    optional    string    body    证书主体信息
  --certs.[N].supportCA.[N]
    optional    array<string>    body    所属的CA列表
  --certs.[N].supportHotUpgrade
    optional    boolean    body    cdk证书 是否支持热升级
  --certs.[N].supportSM
    optional    boolean    body    该证书是否支持商密
  --certs.[N].supportUpdates
    optional    boolean    body    是否支持更新
  --certs.[N].updateCertId
    optional    integer    body    旧证书的ID
  --certs.[N].updateDetail
    optional    string    body    证书更新详情
  --certs.[N].updateProgress
    optional    integer    body    证书更新进度
  --certs.[N].updateStatus
    optional    string    body    证书更新状态
  --certs.[N].updateTime
    optional    string    body    证书更新时间
  --certs.[N].updateType
    optional    integer    body    更新方式 0 默认接口调用   1 cac方式更新
  --certs.[N].usage
    optional    string    body    证书使用场景列表
  --certs.[N].use
    optional    string    body    证书用途
  --certs.[N].version
    optional    integer    body    证书版本
  --componentDescribe
    optional    string    body    部件描述
  --componentId
    optional    integer    body    部件id
  --dateTime
    optional    string    body    当前时间
  --isPreset
    optional    boolean    body    是否预制
  --microServiceName
    optional    string    body    服务名称
  --regionId
    optional    integer    body    所属区域id
  --serviceId
    optional    string    body    服务Id
  --serviceUrl.{*}
    optional    string    body    部件接口地址
  --serviceUrlStr
    optional    string    body    部件接口地址toString
  --updateType
    optional    integer    body    更新方式 0 默认接口调用   1 cac方式更新
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterComponentInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterComponentInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certs": [
      {
        "belongCAId": 1,
        "belongCAName": "value",
        "caType": 1,
        "certAlias": "value",
        "certAliasEn": "value",
        "certChain": "value",
        "certContent": "value",
        "certFormat": "value",
        "certId": 1,
        "certIdSop": "value",
        "certInstanceId": "value",
        "certName": "value",
        "certType": 1,
        "certUsage": "value",
        "clusterId": "value",
        "componentDescribe": "value",
        "dependCertFormat": "value",
        "dependCertId": 1,
        "dependCertName": "value",
        "dependComponentId": 1,
        "dependServiceName": "value",
        "dependType": "value",
        "description": "value",
        "domains": [
          {}
        ],
        "extendMap": {
          "{*}": "value"
        },
        "interlockCertList": [
          {
            "interlockCertName": "value",
            "interlockServiceName": "value"
          }
        ],
        "interlockCertStrings": "value",
        "keyAlgorithm": "value",
        "keySize": 1,
        "microServiceName": "value",
        "namespace": "value",
        "notAfter": "value",
        "notBefore": "value",
        "prefabricateCert": true,
        "priKey": "value",
        "regionId": 1,
        "regionName": "value",
        "relatedComponents": [
          {}
        ],
        "secretName": "value",
        "serviceId": 1,
        "serviceName": "value",
        "smCertList": [
          {}
        ],
        "strExtentions": "value",
        "subjectName": "value",
        "supportCA": [
          {}
        ],
        "supportHotUpgrade": true,
        "supportSM": true,
        "supportUpdates": true,
        "updateCertId": 1,
        "updateDetail": "value",
        "updateProgress": 1,
        "updateStatus": "value",
        "updateTime": "value",
        "updateType": 1,
        "usage": "value",
        "use": "value",
        "version": 1
      }
    ],
    "componentDescribe": "value",
    "componentId": 1,
    "dateTime": "value",
    "isPreset": true,
    "microServiceName": "value",
    "region": "value",
    "regionId": 1,
    "serviceId": "value",
    "serviceName": "value",
    "serviceUrl": {
      "{*}": "value"
    },
    "serviceUrlStr": "value",
    "updateType": 1
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterComponentInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorMsg": "success",
  "resultCode": "00000000"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
