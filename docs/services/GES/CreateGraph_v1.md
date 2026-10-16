# CreateGraph

创建一个图。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/graphs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph.graphSizeTypeIndex
    required    string    body    图规模类型索引。
    - 0：一万边
    - 1：百万边
    - 2：千万边
    - 3：一亿边
    - 4：十亿边
    - 5：百亿边
    - 401：十亿增强边
  --graph.name
    required    string    body    图名称（输入长度在4位到50位之间，必须以字母开头，可以包含字母、数字或者下划线，不能包含其他的特殊字符）。
  --graph.securityGroupId
    required    string    body    安全组ID。
  --graph.subnetId
    required    string    body    指定虚拟私有云下的子网ID。
  --graph.vpcId
    required    string    body    虚拟私有云ID。
  --graph.arch
    optional    string    body    图实例CPU架构类型，取值为x86_64和aarch64。默认取x86_64。
    - x86_64：X64 64位架构。
    - aarch64：ARM 64位架构。
  --graph.dataSource.parameters.edgesetDefaultLabel
    optional    string    body    边数据集默认标签，当前默认为空，可以不填。
  --graph.dataSource.parameters.edgesetFormat
    optional    string    body    边数据集格式。当前仅支持csv。
    
    默认为csv。
  --graph.dataSource.parameters.edgesetPath
    optional    string    body    边数据集文件OBS路径，只支持文件。
  --graph.dataSource.parameters.logDir
    optional    string    body    OBS日志存储目录，用于存储建图过程导入失败的数据和详细日志。
  --graph.dataSource.parameters.parallelEdge.action
    optional    string    body    处理方式，取值为allow，ignore和override，默认为allow。
    - allow表示允许重复边。
    - ignore表示忽略之后的重复边。
    - override表示覆盖之前的重复边。
  --graph.dataSource.parameters.parallelEdge.ignoreLabel
    optional    boolean    body    重复边的定义，是否忽略Label。取值为true或者false，默认取true。
    - true 表示重复边定义不包含Label，即用<源点，终点>标记一条边，不包含Label。
    - false 表示重复边定义包含Label，即用<源点，终点，Label>标记一条边。
  --graph.dataSource.parameters.schemaPath
    optional    string    body    元数据文件OBS路径，只支持文件。
  --graph.dataSource.parameters.vertexsetDefaultLabel
    optional    string    body    点数据集默认标签，当前默认为空，可以不填。
  --graph.dataSource.parameters.vertexsetFormat
    optional    string    body    点数据集格式。当前仅支持csv。
    
    默认为csv。
  --graph.dataSource.parameters.vertexsetPath
    optional    string    body    点数据集OBS路径，只支持文件。
  --graph.dataSource.type
    optional    string    body    数据源类型。取值为OBS，且当前只支持OBS。
  --graph.enableFullTextIndex
    optional    boolean    body    创建的图是否开启全文索引控制，默认不启用，值为false。如果设置为true，十亿增强版-规格版图支持全文索引，创建图时会创建云搜索服务集群。
    >开启全文索引功能。如果CSS服务已经部署，图实例会自动创建CSS集群，图创建时间较长。如果CSS服务没有部署则图创建失败。
  --graph.enableMultiAz
    optional    boolean    body    创建的图是否支持跨可用区（AZ），默认值是false，如果设置为true，系统将会把图中的ECS建在两个可用区中。
    
    如果创建图时，不加该参数，则会将图中的ECS都建在一个可用区中。
  --graph.enableRBAC
    optional    boolean    body    创建的图是否启用细粒度权限控制，默认不启用，值为false。如果设置为true，创建的图所有用户都没有权限，需要调用业务面细粒度权限控制API进行授权操作才可以访问图。
  --graph.encryption.enable
    optional    boolean    body    是否启动加密特性。取值为“true”或者“false”。默认为“false”。
  --graph.encryption.masterKeyId
    optional    string    body    与建图对应的project下，华为云数据加密服务创建的用户主密钥ID。
  --graph.ltsOperationTrace.auditLogGroupName
    optional    string    body    LTS日志组名称。
  --graph.ltsOperationTrace.enableAudit
    optional    boolean    body    是否开启图审计，默认“false”。
  --graph.publicIp.eipId
    optional    string    body    弹性IP的id，当publicBindType设置为bind_existing时，该值为用户某个已创建但尚未绑定的EIP的ID；当publicBindType设置为auto_assign时，该值设置为空。
  --graph.publicIp.publicBindType
    optional    string    body    弹性IP绑定类型，取值如下。
    - auto_assign：自动绑定。
    - bind_existing：使用已有。
  --graph.sys_tags.[N].key
    optional    string    body    企业项目的key填：_sys_enterprise_project_id。
  --graph.sys_tags.[N].value
    optional    string    body    企业项目的id。可以从企业项目获取。
```

## 请求示例

1. 执行 `hcloud GES CreateGraph/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES CreateGraph/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "graph": {
      "arch": "value",
      "dataSource": {
        "parameters": {
          "edgesetDefaultLabel": "value",
          "edgesetFormat": "value",
          "edgesetPath": "value",
          "logDir": "value",
          "parallelEdge": {
            "action": "value",
            "ignoreLabel": true
          },
          "schemaPath": "value",
          "vertexsetDefaultLabel": "value",
          "vertexsetFormat": "value",
          "vertexsetPath": "value"
        },
        "type": "value"
      },
      "enableFullTextIndex": true,
      "enableMultiAz": true,
      "enableRBAC": true,
      "encryption": {
        "enable": true,
        "masterKeyId": "value"
      },
      "graphSizeTypeIndex": "value",
      "ltsOperationTrace": {
        "auditLogGroupName": "value",
        "enableAudit": true
      },
      "name": "value",
      "publicIp": {
        "eipId": "value",
        "publicBindType": "value"
      },
      "securityGroupId": "value",
      "subnetId": "value",
      "sys_tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "vpcId": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GES CreateGraph/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    图ID。
  name
    string    图名称。
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "f1529b88-c958-493e-8452-fccfe932cde1",
  "name": "demo"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
