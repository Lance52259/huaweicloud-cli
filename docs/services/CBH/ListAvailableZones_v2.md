# ListAvailableZones

获取云堡垒机服务可用区信息。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cbs/available-zone`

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
hcloud CBH ListAvailableZones/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zone.[N].region_id
    string    可用区ID。
  availability_zone.[N].id
    string    可用分区ID。
  availability_zone.[N].display_name
    string    可用分区显示名称。
  availability_zone.[N].status
    string    可用分区状态。
    - Running：运行中
  availability_zone.[N].type
    string    可用分区类型。
    - Core：核心可用区
    - Dedicated：专属可用区，只对内部客户开放
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zone": [
    {
      "display_name": "可用区1",
      "id": "cn-north-4a",
      "region_id": "cn-north-4",
      "status": "Running",
      "type": "Core"
    },
    {
      "display_name": "可用区2",
      "id": "cn-north-4b",
      "region_id": "cn-north-4",
      "status": "Running",
      "type": "Core"
    },
    {
      "display_name": "可用区3",
      "id": "cn-north-4c",
      "region_id": "cn-north-4",
      "status": "Running",
      "type": "Core"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
