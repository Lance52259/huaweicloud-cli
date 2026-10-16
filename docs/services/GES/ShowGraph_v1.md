# ShowGraph

根据图ID查询某个图详情。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs/{{graph_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
```

## 请求示例

```bash
hcloud GES ShowGraph/v1 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  graph.id
    string    图ID。
  graph.name
    string    图名称。
  graph.createdBy
    string    图的创建人账号。
  graph.isMultiAz
    string    是否支持跨AZ高可用。
  graph.regionCode
    string    域编码。
  graph.azCode
    string    可用区编码。
  graph.schemaPath.[N].jobId
    string    导入OBS文件对应的jobId。
  graph.schemaPath.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graph.schemaPath.[N].status
    string    OBS文件导入状态。
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graph.edgesetPath.[N].jobId
    string    导入OBS文件对应的jobId。
  graph.edgesetPath.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graph.edgesetPath.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graph.edgesetFormat
    string    边数据集文件格式。
  graph.edgesetDefaultLabel
    string    边数据集文件默认Label。
  graph.vertexsetPath.[N].jobId
    string    导入OBS文件对应的jobId。
  graph.vertexsetPath.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graph.vertexsetPath.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graph.vertexsetFormat
    string    点数据集文件格式。
  graph.vertexsetDefaultLabel
    string    点数据集文件默认Label。
  graph.dataStoreVersion
    string    图版本。
  graph.sys_tags.[N]
    array<string>    企业项目信息，如果未指定则不开启，默认不开启。
  graph.status
    string    图的状态码。
    
    - 100：准备中
    - 200：运行中
    - 201：升级中
    - 202：导入中
    - 203：回滚中
    - 204：导出中
    - 205：清空中
    - 206：扩容准备中
    - 207：扩容中
    - 208：扩容回退中
    - 300：故障
    - 303：创建失败
    - 400：被删除
    - 800：已冻结
    - 900：停止
    - 901：停止中
    - 920：启动中
  graph.actionProgress
    string    图创建进度百分比。
    >只有图状态码为100时返回该字段。
  graph.graphSizeTypeIndex
    string    图规模类型索引。
    
    - 0：一万边
    - 1：百万边
    - 2：千万边
    - 3：一亿边
    - 4：十亿边
    - 5：百亿边
    - 6：千亿边
  graph.vpcId
    string    虚拟私有云ID。
  graph.subnetId
    string    指定虚拟私有云下的子网ID。
  graph.securityGroupId
    string    安全组ID。
  graph.replication
    integer    副本个数，默认为1。
  graph.created
    string    图创建时间。
  graph.updated
    string    图更新时间。
  graph.privateIp
    string    图实例私有网络访问地址，通过该IP用户可以通过私有网络中已部署的弹性云服务器对图实例进行访问。
  graph.publicIp
    string    图实例公网访问地址，通过该IP用户可以从互联网对图实例进行访问。
  graph.arch
    string    图实例CPU架构类型，取值为x86_64和aarch64。
  graph.encrypted
    boolean    是否加密。默认值为“false”，默认不加密。
  graph.masterKeyId
    string    用户主密钥ID。
  graph.masterKeyName
    string    用户主密钥名称。
  graph.enableRBAC
    boolean    是否启用细粒度权限控制。
  graph.enableFulltextIndex
    boolean    是否启用全文索引。
  graph.enableHyG
    boolean    是否启用HyG，该参数只对千亿规格图生效
  graph.trafficIpList.[N]
    array<string>    图实例私有网络访问物理地址列表。为了防止浮动IP切换造成业务闪断，我们推荐您通过轮询的方式使用物理IP访问图实例。
  graph.cryptAlgorithm
    string    图实例加密算法，取值为：
    
    - generalCipher：国际算法
    - SMcompatible：商密算法（兼容国际）
  graph.enableHttps
    boolean    是否开启安全模式，开启安全模式会对性能有较大影响。
  graph.tags.[N]
    array<object>    标签列表，每个标签用<key,value>键值对表示。
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "graph": {
    "azCode": "cn-north-1a",
    "created": "2018-07-23T04:09:44",
    "dataStoreVersion": "1.0.5",
    "edgesetPath": [
      {
        "jobId": "ff80808167bb90340167bc7445670428",
        "path": "ges-graphs/demo_movie/edge.csv",
        "status": "success"
      }
    ],
    "graphSizeTypeIndex": "1",
    "id": "f1529b88-c958-493e-8452-fccfe932cde1",
    "name": "demo",
    "privateIp": "192.168.0.4",
    "publicIp": "49.4.81.183",
    "regionCode": "cn-north-1",
    "schemaPath": [
      {
        "jobId": "ff80808167bb90340167bc7445670428",
        "path": "ges-graphs/demo_movie/schema.xml",
        "status": "success"
      }
    ],
    "securityGroupId": "11d27338-8649-4076-8579-5ebc1a60f79e",
    "status": "200",
    "subnetId": "dc018ec3-67d1-46c9-b2fc-19d83367f4e2",
    "vertexsetPath": [
      {
        "jobId": "ff80808167bb90340167bc7445670428",
        "path": "",
        "status": "success"
      }
    ],
    "vpcId": "2d8af840-fd57-4e3b-a8f1-cda0f55ccd99"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
