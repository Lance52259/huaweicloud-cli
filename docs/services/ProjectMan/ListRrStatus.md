# ListRrStatus

根据RR的id获取RR的状态

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/programs/{{program_id}}/rr-status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --rr_ids.[N]
    optional    array<string>    body    需要操作的RR列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListRrStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListRrStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ListRrStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
