# ShowDatastores

查询CDM集群支持的版本。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/datastores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CDM ShowDatastores --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastores.[N].id
    string    服务ID，用于区分不同服务。
  datastores.[N].name
    string    服务名称。
  datastores.[N].bigclusterEnable
    boolean    是否支持大规格集群。
  datastores.[N].defaultVersion
    string    默认版本。
  datastores.[N].versions.[N].active
    string    版本状态。
  datastores.[N].versions.[N].id
    string    版本ID。
  datastores.[N].versions.[N].image
    string    版本镜像。
  datastores.[N].versions.[N].name
    string    版本名称。
  datastores.[N].versions.[N].packages
    string    版本的包。
  datastores.[N].versions.[N].datastore
    string    服务ID，用于区分不同服务。
  datastores.[N].versions.[N].links.[N].rel
    string    关系
  datastores.[N].versions.[N].links.[N].href
    string    链接地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "bigclusterEnable": false,
    "defaultVersion": "2.9.3.300",
    "id": "736270b9-27c7-4f03-823b-447d8245e1c2",
    "links": null,
    "name": "cdm",
    "versions": [
      {
        "active": "1",
        "datastore": "736270b9-27c7-4f03-823b-447d8245e1c2",
        "id": "e8a8b8cc-63f8-4fb5-8d4a-24c502317b11",
        "image": null,
        "links": [
          {
            "href": "https://10.63.25.93:443/rds/v1.0/datastores/736270b9-27c7-4f03-823b-447d8245e1c2",
            "rel": "self"
          },
          {
            "href": "https://10.63.25.93:443/datastores/736270b9-27c7-4f03-823b-447d8245e1c2",
            "rel": "bookmark"
          }
        ],
        "name": "2.9.3.300",
        "packages": "cdm"
      }
    ]
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
