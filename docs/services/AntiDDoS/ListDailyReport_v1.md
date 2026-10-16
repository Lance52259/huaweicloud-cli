# ListDailyReport

查询指定EIP在过去24小时之内的防护流量信息，流量的间隔时间单位为5分钟。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}/daily`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --floating_ip_id
    required    string    path    用户EIP对应的ID
  --ip
    optional    string    query    用户EIP
```

## 请求示例

```bash
hcloud AntiDDoS ListDailyReport/v1 --cli-profile=profileName --project_id=value --floating_ip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].period_start
    integer    开始时间
  data.[N].bps_in
    integer    入流量（bit/s）
  data.[N].bps_attack
    integer    攻击流量（bit/s）
  data.[N].total_bps
    integer    总流量
  data.[N].pps_in
    integer    入报文速率（个/s）
  data.[N].pps_attack
    integer    攻击文速率（个/s）
  data.[N].total_pps
    integer    总报文速率
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "bps_attack": 0,
      "bps_in": 0,
      "period_start": 1606188642720,
      "pps_attack": 0,
      "pps_in": 0,
      "total_bps": 0,
      "total_pps": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
