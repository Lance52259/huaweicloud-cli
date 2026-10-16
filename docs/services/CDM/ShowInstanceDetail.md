# ShowInstanceDetail

查询集群实例信息。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，获取方法请参见[获取集群列表](ListClusters.xml)。
```

## 请求示例

```bash
hcloud CDM ShowInstanceDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance.configurationStatus
    string    节点配置状态：
    - In-Sync：配置已同步。
    - Applying：配置中。
    - Sync-Failure：配置失败。
  instance.paramsGroupId
    string    配置ID
  instance.type
    string    配置服务类型，这里为cdm
  instance.role
    string    实例模式，这里为Standalone
  instance.subnetid
    string    实例的子网ID
  instance.securegroup
    string    安全组ID
  instance.vpc
    string    实例的VPC ID
  instance.azcode
    string    可用区名称
  instance.region
    string    局点名称
  instance.created
    string    实例创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  instance.updated
    string    实例更新时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  instance.name
    string    实例名称
  instance.id
    string    实例ID
  instance.flavor.id
    string    节点虚拟机的规格ID。
  instance.flavor.links.[N].rel
    string    关系
  instance.flavor.links.[N].href
    string    链接地址
  instance.datastore.type
    string    类型，一般为cdm。
  instance.datastore.version
    string    集群版本。
  instance.dbuser
    string    数据库用户，这里为cdm。
  instance.payModel
    integer    付费模式：
    - 0：按需
    - 1：包周期
  instance.publicIp
    string    集群绑定的公网地址
  instance.trafficIp
    string    集群的内网地址
  instance.trafficIpv6
    string    集群的内网IPv6地址
  instance.cluster_id
    string    集群ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": {
    "azcode": "xxx-xxx-xxxa",
    "cluster_id": "2d9ac57e-3ebf-4557-86d5-89ae750ff61c",
    "configurationStatus": "In-Sync",
    "created": "2018-09-05T08:38:25",
    "datastore": {
      "type": "cdm",
      "version": "2.9.3.300"
    },
    "dbuser": "cdm",
    "flavor": {
      "id": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6",
      "links": []
    },
    "id": "2c529048-ed06-4bcb-a48e-bf1800e1f496",
    "name": "test-cdm-dn-1-1",
    "paramsGroupId": "26084bb9-e74b-47d5-8be6-c0fbee9449d5",
    "payModel": 0,
    "publicIp": "49.xx.xx.10",
    "region": "xxx-xxx-xxx",
    "securegroup": "560a3642-ddb1-4e93-a4bb-e484ae975127",
    "subnetid": "9e4049b5-19a6-48fe-b5a2-2857c842fe56",
    "trafficIp": "192.168.0.128",
    "trafficIpv6": null,
    "type": "cdm",
    "updated": "2018-09-05T08:38:25",
    "vpc": "f35aee01-c4a3-47c1-8d92-9df430537de4"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
