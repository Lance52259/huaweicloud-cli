# ShowFlavors

按版本ID查询所有兼容规格。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/datastores/{{datastore_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_id
    required    string    path    版本ID，获取方法请参见[CDM支持的版本](ShowDatastores.xml)。
```

## 请求示例

```bash
hcloud CDM ShowFlavors --cli-profile=profileName --project_id=value --datastore_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    服务ID，用于区分不同服务。
  dbname
    string    db名称，一般为cdm。
  versions.[N].id
    string    版本ID。
  versions.[N].name
    string    版本名称。
  versions.[N].flavors.[N].cpu
    integer    CPU。
  versions.[N].flavors.[N].ram
    integer    内存。
  versions.[N].flavors.[N].name
    string    规格名称。
  versions.[N].flavors.[N].region
    string    region。
  versions.[N].flavors.[N].typename
    string    类型名称。
  versions.[N].flavors.[N].clusterMode
    string    集群模式。
  versions.[N].flavors.[N].status
    string    规格状态。
  versions.[N].flavors.[N].str_id
    string    规格ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dbname": "cdm",
  "id": "736270b9-27c7-4f03-823b-447d8245e1c2",
  "versions": [
    {
      "flavors": [
        {
          "clusterMode": "sharding",
          "cpu": 4,
          "name": "cdm.small",
          "ram": 8,
          "region": "xxx-xxx-xxx",
          "status": "abandon",
          "str_id": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6",
          "typename": "cdm"
        }
      ],
      "id": "e8a8b8cc-63f8-4fb5-8d4a-24c502317b11",
      "name": "2.9.3.300"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
