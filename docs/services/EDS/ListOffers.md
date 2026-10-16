# ListOffers

查询指定连接器下的offer列表

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/offers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
  --offer_name
    optional    string    body    邀约名称
  --page
    optional    integer    body    分页
  --size
    optional    integer    body    分页大小
```

## 请求示例

1. 执行 `hcloud EDS ListOffers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EDS ListOffers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "offer_name": "value",
    "page": 1,
    "size": 1
  },
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud EDS ListOffers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  entities.[N].offer_id
    string    合约ID
  entities.[N].offer_code
    string    合约编码
  entities.[N].offer_name
    string    合约名称
  entities.[N].offer_description
    string    合约描述
  entities.[N].create_time
    string    合约创建时间
  entities.[N].offer_status
    string    合约状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entities": [
    {
      "create_time": "string",
      "offer_code": "string",
      "offer_description": "string",
      "offer_id": "string",
      "offer_name": "string",
      "offer_status": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
