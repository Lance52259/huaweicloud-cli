# ListAttackStatistic

根据防火墙攻击日志，查询攻击统计信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/attack-statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --item
    required    string    query    **参数解释**：
    聚合类型
    **约束限制**：
    不涉及
    **取值范围**：
    dst TOP攻击目的统计
    src TOP攻击来源统计
    **默认取值**：
    不涉及
  --log_type
    required    string    query    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --direction
    optional    string    query    **参数解释**：
    会话方向
    **约束限制**：
    不涉及
    **取值范围**：
    in2out为出云方向 out2in为入云方向
    **默认取值**：
    不涉及
  --end_time
    optional    integer    query    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --range
    optional    integer    query    **参数解释**：
    时间范围 
    **约束限制**：
    不涉及
    **取值范围**：
    0为近一时 1近一天 2近七天  
    **默认取值**：
    不涉及
  --size
    optional    integer    query    **参数解释**：
    聚合条数
    **约束限制**：
    不涉及
    **取值范围**：
    0到100条
    **默认取值**：
    50
  --start_time
    optional    integer    query    **参数解释**：
    开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --vgw_id
    optional    array<string>    query    **参数解释**：
    VGW ID
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListAttackStatistic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAttackStatistic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "direction": "value",
    "end_time": 1,
    "fw_instance_id": "value",
    "item": "value",
    "log_type": "value",
    "range": 1,
    "size": 1,
    "start_time": 1,
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ListAttackStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].apps.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.[N].apps.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.[N].apps.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.[N].associated_name
    string    **参数解释**：
    绑定资源名称
    **取值范围**：
    不涉及
  data.[N].associated_type
    string    **参数解释**：
    绑定资源类型
    **取值范围**：
    PORT：IPV4云服务器
    IPV6_PORT：IPV6云服务器
  data.[N].attack_count
    integer    **参数解释**：
    攻击次数
    **取值范围**：
    不涉及
  data.[N].attack_type
    string    **参数解释**：
    攻击类型
    **取值范围**：
    Access Control：访问控制
    Vulnerability scanning：漏洞扫描
    Email attack：邮件攻击
    Vulnerability Attack：漏洞攻击
    Web attack：Web攻击
    password attack：密码攻击
    Hijacking attack：劫持攻击
    Protocol exception：协议异常
    Trojan horse：特洛伊木马
  data.[N].deny_count
    integer    **参数解释**：
    拦截次数
    **取值范围**：
    不涉及
  data.[N].dst_ports.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.[N].dst_ports.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.[N].dst_ports.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.[N].ip
    string    **参数解释**：
    IP地址
    **取值范围**：
    不涉及
  data.[N].latest_time
    integer    **参数解释**：
    最近攻击时间
    **取值范围**：
    不涉及
  data.[N].region_id
    string    **参数解释**：
    地区ID
    **取值范围**：
    不涉及
  data.[N].region_name
    string    **参数解释**：
    地区名称
    **取值范围**：
    不涉及
  data.[N].src_type
    string    **参数解释**：
    攻击来源类型
    **取值范围**：
    不涉及
  data.[N].vgw_id
    string    **参数解释**：
    vgw Id
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "apps": [
        {
          "count": 23,
          "item": "UDP-ANY"
        }
      ],
      "attack_count": 23,
      "attack_type": "Vulnerability Exploit Attack",
      "deny_count": 0,
      "dst_ports": [
        {
          "count": 23,
          "item": "9034"
        }
      ],
      "ip": "110.41.54.9",
      "latest_time": 1750675436000,
      "region_id": "US",
      "src_type": "out2in"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200007",
  "error_msg": "时间范围错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
