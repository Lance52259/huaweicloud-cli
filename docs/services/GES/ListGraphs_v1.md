# ListGraphs

查询当前租户所有的图。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页资源数量的最大值，默认为10。
  --offset
    optional    integer    query    本次请求的起始位置，默认为0。
```

## 请求示例

```bash
hcloud GES ListGraphs/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  graphCount
    integer    图总个数。请求失败时为空。
  graphs.[N].id
    string    图ID。
  graphs.[N].name
    string    图名称。
  graphs.[N].createdBy
    string    图的创建人账号。
  graphs.[N].isMultiAz
    string    是否支持跨AZ高可用。
  graphs.[N].regionCode
    string    域编码。
  graphs.[N].azCode
    string    可用区编码。
  graphs.[N].schemaPath.[N].jobId
    string    导入OBS文件对应的jobId。
  graphs.[N].schemaPath.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graphs.[N].schemaPath.[N].status
    string    OBS文件导入状态。
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graphs.[N].edgesetPath.[N].jobId
    string    导入OBS文件对应的jobId。
  graphs.[N].edgesetPath.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graphs.[N].edgesetPath.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graphs.[N].edgesetFormat
    string    边数据集文件格式。
  graphs.[N].edgesetDefaultLabel
    string    边数据集文件默认Label。
  graphs.[N].vertexsetPath.[N].jobId
    string    导入OBS文件对应的jobId。
  graphs.[N].vertexsetPath.[N].path
    string    OBS存储路径，不包含OBS Endpoint。
  graphs.[N].vertexsetPath.[N].status
    string    OBS文件导入状态。
    
    - success：完全导入成功
    - partiallyFailed：部分失败
    - failed：完全导入失败
  graphs.[N].vertexsetFormat
    string    点数据集文件格式。
  graphs.[N].vertexsetDefaultLabel
    string    点数据集文件默认Label。
  graphs.[N].dataStoreVersion
    string    图版本。
  graphs.[N].sys_tags.[N]
    array<string>    企业项目信息，如果未指定则不开启，默认不开启。
  graphs.[N].status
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
  graphs.[N].actionProgress
    string    图创建进度百分比。
    >只有图状态码为100时返回该字段。
  graphs.[N].graphSizeTypeIndex
    string    图规模类型索引。
    
    - 0：一万边
    - 1：百万边
    - 2：千万边
    - 3：一亿边
    - 4：十亿边
    - 5：百亿边
    - 6：千亿边
  graphs.[N].vpcId
    string    虚拟私有云ID。
  graphs.[N].subnetId
    string    指定虚拟私有云下的子网ID。
  graphs.[N].securityGroupId
    string    安全组ID。
  graphs.[N].replication
    integer    副本个数，默认为1。
  graphs.[N].created
    string    图创建时间。
  graphs.[N].updated
    string    图更新时间。
  graphs.[N].privateIp
    string    图实例私有网络访问地址，通过该IP用户可以通过私有网络中已部署的弹性云服务器对图实例进行访问。
  graphs.[N].publicIp
    string    图实例公网访问地址，通过该IP用户可以从互联网对图实例进行访问。
  graphs.[N].arch
    string    图实例CPU架构类型，取值为x86_64和aarch64。
  graphs.[N].encrypted
    boolean    是否加密。默认值为“false”，默认不加密。
  graphs.[N].masterKeyId
    string    用户主密钥ID。
  graphs.[N].masterKeyName
    string    用户主密钥名称。
  graphs.[N].enableRBAC
    boolean    是否启用细粒度权限控制。
  graphs.[N].enableFulltextIndex
    boolean    是否启用全文索引。
  graphs.[N].enableHyG
    boolean    是否启用HyG，该参数只对千亿规格图生效
  graphs.[N].trafficIpList.[N]
    array<string>    图实例私有网络访问物理地址列表。为了防止浮动IP切换造成业务闪断，我们推荐您通过轮询的方式使用物理IP访问图实例。
  graphs.[N].cryptAlgorithm
    string    图实例加密算法，取值为：
    
    - generalCipher：国际算法
    - SMcompatible：商密算法（兼容国际）
  graphs.[N].enableHttps
    boolean    是否开启安全模式，开启安全模式会对性能有较大影响。
  graphs.[N].tags.[N]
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
  "graphCount": 2,
  "graphs": [
    {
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
      "updated": "2018-07-23T04:09:44",
      "vertexsetPath": [
        {
          "jobId": "ff80808167bb90340167bc7445670428",
          "path": "",
          "status": "success"
        }
      ],
      "vpcId": "2d8af840-fd57-4e3b-a8f1-cda0f55ccd99"
    },
    {
      "azCode": "cn-north-1a",
      "created": "2018-07-18T13:30:16",
      "dataStoreVersion": "1.0.5",
      "edgesetPath": [
        {
          "jobId": "ff80808167bb90340167bc7445670428",
          "path": "ges-graphs/demo_movie/edge.csv",
          "status": "success"
        }
      ],
      "graphSizeTypeIndex": "2",
      "id": "53205529-026b-455a-9e07-228fae4b12b9",
      "name": "ges_c5de",
      "privateIp": "192.168.0.168",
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
      "updated": "2018-07-18T13:30:16",
      "vertexsetPath": [
        {
          "jobId": "ff80808167bb90340167bc7445670428",
          "path": "",
          "status": "success"
        }
      ],
      "vpcId": "2d8af840-fd57-4e3b-a8f1-cda0f55ccd99"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
