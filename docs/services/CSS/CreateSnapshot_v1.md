# CreateSnapshot

该接口用于手动创建一个快照。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定要创建快照的集群ID。
  --name
    required    string    body    快照名称，快照名称在4位到64位之间，必须以字母开头，可以包含字母、数字、中划线或者下划线，注意字母不能大写且不能包含其他特殊字符。
  --description
    optional    string    body    快照描述，0～256个字符，不能包含!<>=&\"'字符。
  --indices
    optional    string    body    指定要备份的索引名称，多个索引用逗号隔开，默认备份所有索引。支持使用“\*”匹配多个索引，例如：2018-06\*，表示备份名称前缀是2018-06的所有索引的数据。
    
    0～1024个字符，不能包含空格和大写字母，且不能包含\"\\<|>/?特殊字符。
```

## 请求示例

1. 执行 `hcloud CSS CreateSnapshot/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateSnapshot/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "indices": "value",
    "name": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateSnapshot/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  backup.id
    string    快照id。
  backup.name
    string    快照名称。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "backup": {
    "id": "9dc4f5c9-33c0-45c7-9378-ae35ae350682",
    "name": "snapshot_101"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
