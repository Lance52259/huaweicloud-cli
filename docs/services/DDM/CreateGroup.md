# CreateGroup

创建组

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --name
    required    string    body    组名称
  --nodes.[N].available_zone
    required    string    body    节点可用区
  --nodes.[N].subnet_id
    required    string    body    子网ID
  --type
    required    string    body    组类型，type：rw读写、r只读
  --flavor_id
    optional    string    body    节点规格ID（规格ID和规格码必须传一个）。
  --flavor_ref
    optional    string    body    节点规格码（规格ID和规格码必须传一个）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM CreateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "flavor_id": "243a21f1-2e34-4240-b0aa-53236badb84a",
    "flavor_ref": "243a21f1-2e34-4240-b0aa-53236badb84a",
    "name": "gourp-d3ds",
    "nodes": [
      {
        "available_zone": "cn-southwest-244a",
        "subnet_id": "22774dc2-abe8-4435-85b1-c9b997518a5d"
      }
    ],
    "type": "rw"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance_id
    string    DDM实例ID。
  job_id
    string    任务ID，仅创建按需实例时会返回该参数。
  group_id
    string    组ID，仅创建按需实例时会返回该参数。
  order_id
    string    订单号，创建包年包月时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "group_id": "b4153b807b1a4f83870bf868fcc4f4ea****",
  "job_id": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
