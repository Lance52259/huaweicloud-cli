# ListSpecIssueStayTimes

获取指定工作项停留时间

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/issues/duration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --issue_ids.[N]
    optional    array<string>    body    工作项id字符串
  --project_id
    optional    string    body    项目uuid
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListSpecIssueStayTimes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListSpecIssueStayTimes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "issue_ids": [
      {}
    ],
    "project_id": "41bd3eab86544863b8fc92ffcd35e3c8"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ListSpecIssueStayTimes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fails.[N]
    array<string>    工作项id字符串
  data.[N].id
    string    工作项id字符串
  data.[N].stay_time
    integer    停留时间（单位：秒）
  total_stay_time
    integer    停留时间求和（单位：秒）
  total
    integer    停留时间求和的工作项个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"fails\": [\n\t\t\"1212123\"\n\t],\n\t\"data\": [\n\t\t{\n\t\t\t\"id\": \"6330741\",\n\t\t\t\"stay_time\": 1238172\n\t\t}\n\t],\n\t\"total_stay_time\": 1238172,\n\t\"total\": 1\n}"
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
