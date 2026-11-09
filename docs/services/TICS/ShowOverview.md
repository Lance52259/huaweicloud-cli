# ShowOverview

查询当前租户的联盟及代理统计数量

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/overview/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud TICS ShowOverview --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_cnt
    integer    可信节点数
  instance_cnt
    integer    作业执行历史数
  league_cnt
    integer    有效联盟数
  notice_to_handle_cnt
    integer    待处理消息通知数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_cnt": 2,
  "instance_cnt": 2,
  "league_cnt": 1,
  "notice_to_handle_cnt": 0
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
