# ShowProxyVersion

查询代理实例小版本

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/{{engine_name}}/proxy-version`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --engine_name
    required    string    path    engine
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowProxyVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowProxyVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "engine_name": "value",
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowProxyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_upgrade": true,
  "current_version": "2.23.12.000",
  "latest_version": "2.24.03.000",
  "risk": {
    "guidance": "https://support.huaweicloud.com/usermanual-taurusdb/taurusdb_11_0044.html",
    "influence": "升级会重启实例，服务可能会出现1次30秒内的闪断，请您尽量在业务低峰期执行该操作，并确保您的应用有自动重连机制。",
    "level": 1,
    "service_impact_duration": "30秒内。",
    "suggest": "此内核版本存在性能问题，最新版本已经优化该问题，建议客户业务低峰期升级小版本到最新版本。如对上述风险或者版本信息有疑问，您可登录华为云官网提交工单进行咨询。",
    "upgrade_duration": "5-10分钟。"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
