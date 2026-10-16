# ListRrStatus

根据RR的id获取RR的状态

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/programs/{{program_id}}/rr-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --rr_ids.[N]
    optional    array<string>    body    需要操作的RR列表
```

## 请求示例

1. 执行 `hcloud ProjectMan ListRrStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListRrStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rr_ids": [
      {}
    ]
  },
  "path": {
    "program_id": "value"
  }
}
```

```bash
hcloud ProjectMan ListRrStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rr_status_list.[N].rr_id
    string    RR id
  rr_status_list.[N].status.id
    string    状态id
  rr_status_list.[N].status.label
    string    状态对应的页面显示含义
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rr_status_list": [
    {
      "rr_id": "4659830057079767040",
      "status": {
        "id": "21",
        "label": "待分析"
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
