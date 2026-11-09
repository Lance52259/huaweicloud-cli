# CreateSnapshot

该接口用于手动创建一个快照。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS CreateSnapshot/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateSnapshot/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "indices": "myindex1,myindex2",
    "name": "snapshot_001"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS CreateSnapshot/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
