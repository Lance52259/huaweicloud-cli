# GetSystemJobDetail

查询内部作业详情

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/system-jobs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    作业id
```

## 请求示例

```bash
hcloud Octopus GetSystemJobDetail --cli-profile=profileName --project_id=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    元数据
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.item
    string    内部作业详情
  payload.item.create_at
    integer    创建时间，UTC标准时间毫秒时间戳
  payload.item.data_id
    string    数据id
  payload.item.end_at
    integer    结束时间，UTC标准时间毫秒时间戳
  payload.item.id
    integer    作业id
  payload.item.project_id
    string    项目id
  payload.item.start_at
    integer    开始时间，UTC标准时间毫秒时间戳
  payload.item.status
    string    作业状态
  payload.item.type
    string    内部作业类型
  payload.item.update_at
    integer    更新时间，UTC标准时间毫秒时间戳
  payload.item.user_id
    string    用户id
  payload.item.workspace_id
    string    工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": {
      "create_at": 0,
      "data_id": "string",
      "end_at": 0,
      "id": 0,
      "project_id": "string",
      "start_at": 0,
      "status": "QUEUING(排队中)",
      "type": "PACKAGE_IMPORT(数据包导入)",
      "update_at": 0,
      "user_id": "string",
      "workspace_id": "string"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
