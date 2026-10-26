# ShowDDoSPeak

查询高防入流量峰值、攻击流量峰值、DDoS攻击次数

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/instances/{{instance_id}}/ddos-info/flow/peak`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    实例id
  --end_time
    required    string    query    结束时间（毫秒时间戳）
  --ip
    required    string    query    高防IP
  --start_time
    required    string    query    开始时间（毫秒时间戳）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD ShowDDoSPeak/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ShowDDoSPeak/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "end_time": "value",
    "ip": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD ShowDDoSPeak/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attack_kbytes_total
    integer    攻击流量
  attack_pps_peak
    integer    攻击流量峰值包速率
  in_pps_peak
    integer    入流量峰值包速率
  attack_bps_peak
    integer    攻击流量峰值
  in_bps_peak
    integer    入流量峰值
  ddos_count
    integer    攻击数量
  utime
    integer    峰值时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attack_bps_peak": 81,
  "attack_kbytes_total": 81,
  "attack_pps_peak": 81,
  "ddos_count": 80,
  "in_bps_peak": 9,
  "in_pps_peak": 81,
  "utime": 48
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
