# ListPeak

查询流量峰值、攻击计数

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/aad/instances/{{instance_id}}/{{ip}}/ddos-statistics`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    实例Id
  --ip
    required    string    path    单个 IP
  --end_time
    required    string    query    结束时间，毫秒时间戳
  --start_time
    required    string    query    开始时间，毫秒时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD ListPeak/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListPeak/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "ip": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD ListPeak/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attack_kbps_peak
    number    攻击峰值
  in_kbps_peak
    number    流量峰值
  ddos_count
    number    攻击次数
  timestamp
    number    攻击峰值发生时间点
  vip
    string    高防IP
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attack_kbps_peak": 200000000,
  "ddos_count": 24691,
  "in_kbps_peak": 0,
  "timestamp": 1671415200000,
  "vip": "100.10.10.10"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
