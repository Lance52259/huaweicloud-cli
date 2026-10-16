# ShowEventAttackTag

查询攻击标识分布统计列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/attack-tag`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**:
    事件类别
    **约束限制**:
    必填
    **取值范围**:
    - host : 主机安全事件
    - container : 容器安全事件
    - serverless : serverless场景安全事件
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**：
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
    
    **默认取值**:
    不涉及
  --att_ck
    optional    string    query    **参数解释**：
    ATT&CK攻击阶段
    **约束限制**:
    不涉及
    **取值范围**:
    - Reconnaissance：侦察
    - Initial Access：初始访问
    - Execution：执行
    - Persistence：持久化
    - Privilege Escalation：权限提升
    - Defense Evasion：防御绕过
    - Credential Access：凭据访问
    - Command and Control：命令与控制
    - Impact：影响破坏
    
    **默认取值**:
    不涉及
  --attack_tag
    optional    string    query    **参数解释**：
    攻击标识
    **约束限制**:
    不涉及
    **取值范围**:
    - attack_success：攻击成功
    - attack_attempt：攻击尝试
    - attack_blocked：攻击被阻断
    - abnormal_behavior：异常行为
    - collapsible_host：主机失陷
    - system_vulnerability：系统脆弱性
    
    **默认取值**:
    不涉及
  --container_name
    optional    string    query    **参数解释**：
    容器实例名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-512位
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --event_name
    optional    string    query    **参数解释**：
    告警名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --event_type
    optional    integer    query    **参数解释**:
    事件类型
    **约束限制**:
    不涉及
    **取值范围**:
    - 1001：通用恶意软件
    - 1002：病毒
    - 1003：蠕虫
    - 1004：木马
    - 1005：僵尸网络
    - 1006：后门
    - 1010：Rootkit
    - 1011：勒索软件
    - 1012：黑客工具
    - 1015：Webshell
    - 1016：挖矿
    - 1017：反弹Shell
    - 2001：一般漏洞利用
    - 2012：远程代码执行
    - 2047：Redis漏洞利用
    - 2048：Hadoop漏洞利用
    - 2049：MySQL漏洞利用
    - 3002：文件提权
    - 3003：进程提权
    - 3004：关键文件变更
    - 3005：文件/目录变更
    - 3007：进程异常行为
    - 3015：高危命令执行
    - 3018：异常Shell
    - 3026：crontab提权
    - 3027：Crontab可疑任务
    - 3029：系统安全防护被禁用
    - 3030：备份删除
    - 3031：异常注册表操作
    - 3036：容器镜像阻断
    - 4002：暴力破解
    - 4004：异常登录
    - 4006：非法系统账号
    - 4014：用户账号添加
    - 4020：用户密码窃取
    - 6002：端口扫描
    - 6003：主机扫描
    - 13001：Kubernetes事件删除
    - 13002：Pod异常行为
    - 13003：枚举用户信息
    - 13004：绑定集群用户角色
    
    **默认取值**:
    不涉及
  --handle_status
    optional    string    query    **参数解释**：
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**：
    服务器ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --host_name
    optional    string    query    **参数解释**：
    服务器名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --last_days
    optional    integer    query    **参数解释**:
    查询时间范围天数，与自定义查询时间begin_time，end_time互斥。
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值30
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**：
    服务器私有IP
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --public_ip
    optional    string    query    **参数解释**：
    服务器公网IP
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --severity
    optional    string    query    **参数解释**：
    威胁等级
    **约束限制**:
    不涉及
    **取值范围**:
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：危急
    
    **默认取值**:
    不涉及
  --severity_list
    optional    array<string>    query    **参数解释**：
    威胁等级
    **约束限制**:
    不涉及
    **取值范围**:
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：危急
    
    **默认取值**:
    不涉及
  --tag_list
    optional    array<string>    query    事件标签列表，例如:["热点事件"]
```

## 请求示例

1. 执行 `hcloud HSS ShowEventAttackTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowEventAttackTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "att_ck": "value",
    "attack_tag": "value",
    "category": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "event_name": "value",
    "event_type": 1,
    "handle_status": "value",
    "host_id": "value",
    "host_name": "value",
    "last_days": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severity": "value",
    "severity_list": [
      "value1"
    ],
    "tag_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud HSS ShowEventAttackTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attack_success_num
    integer    **参数解释**:
    攻击成功阶段的数量
    **取值范围**:
    最小值0，最大值2147483647
  attack_attempt_num
    integer    **参数解释**:
    攻击尝试阶段的数量
    **取值范围**:
    最小值0，最大值2147483647
  attack_blocked_num
    integer    **参数解释**:
    攻击被阻断阶段的数量
    **取值范围**:
    最小值0，最大值2147483647
  abnormal_behavior_num
    integer    **参数解释**:
    异常行为阶段的数量
    **取值范围**:
    最小值0，最大值2147483647
  collapsible_host_num
    integer    **参数解释**:
    主机失陷阶段的数量
    **取值范围**:
    最小值0，最大值2147483647
  system_vulnerability_num
    integer    **参数解释**:
    系统脆弱性阶段的数量
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "abnormal_behavior_num": 10,
  "attack_attempt_num": 10,
  "attack_blocked_num": 10,
  "attack_success_num": 10,
  "collapsible_host_num": 10,
  "system_vulnerability_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
