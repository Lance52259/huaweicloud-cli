# ListWeeklyReports

查询用户所有Anti-DDoS防护周统计情况，包括一周内DDoS拦截次数和攻击次数、以及按照被攻击次数进行的排名信息等统计数据。系统支持当前时间之前四周的周统计数据查询，超过这个时间的请求是查询不到统计数据的。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos/weekly`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --period_start_date
    optional    string    query    每周的起始时间
```

## 请求示例

```bash
hcloud AntiDDoS ListWeeklyReports/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ddos_intercept_times
    integer    一周内DDoS拦截次数
  weekdata.[N].ddos_intercept_times
    integer    DDoS拦截次数
  weekdata.[N].ddos_blackhole_times
    integer    DDoS黑洞次数
  weekdata.[N].max_attack_bps
    integer    最大攻击流量
  weekdata.[N].max_attack_conns
    integer    最大攻击连接数
  weekdata.[N].period_start_date
    integer    开始时间
  top10.[N].floating_ip_address
    string    弹性IP地址
  top10.[N].times
    integer    DDoS拦截次数，包括清洗和黑洞
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ddos_intercept_times": 0,
  "top10": [],
  "weekdata": [
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605496722606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605583122606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605669522606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605755922606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605842322606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1605928722606
    },
    {
      "ddos_blackhole_times": 0,
      "ddos_intercept_times": 0,
      "max_attack_bps": 0,
      "max_attack_conns": 0,
      "period_start_date": 1606015122606
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
