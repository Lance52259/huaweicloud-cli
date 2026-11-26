# ListEventType

查询事件类型统计列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/event-type`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**:
    事件类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host : 主机安全事件
    - container : 容器安全事件
    - serverless : serverless场景安全事件
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    资产重要性，包含如下3种
      - important ：重要资产
      - common ：一般资产
      - test ：测试资产
  --att_ck
    optional    string    query    ATT&CK攻击阶，包含如下：
      - Reconnaissance : 侦察
      - Initial Access : 初始访问
      - Execution : 执行
      - Persistence : 持久化
      - Privilege Escalation : 权限提升
      - Defense Evasion : 防御绕过
      - Credential Access : 凭据访问
      - Command and Control : 命令与控制
      - Impact : 影响破坏
  --attack_tag
    optional    string    query    攻击标识，包含如下：
      - attack_success : 攻击成功
      - attack_attempt : 攻击尝试
      - attack_blocked : 攻击被阻断
      - abnormal_behavior : 异常行为
      - collapsible_host : 主机失陷
      - system_vulnerability : 系统脆弱性
  --begin_time
    optional    integer    query    **参数解释**:
    开始时间，13位时间戳
    **约束限制**:
    需小于等于end_time，未传end_time时默认查询至当前时间
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
    **默认取值**:
    不涉及
  --container_name
    optional    string    query    容器实例名称
  --end_time
    optional    integer    query    **参数解释**:
    结束时间，13位时间戳
    **约束限制**:
    需大于等于begin_time，未传begin_time时默认从时间戳0开始查询
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
    **默认取值**:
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
    optional    string    query    告警名称
  --handle_status
    optional    string    query    处置状态，包含如下:
      - unhandled ：未处理
      - handled : 已处理
  --host_id
    optional    string    query    服务器ID
  --host_name
    optional    string    query    服务器名称
  --last_days
    optional    integer    query    查询时间范围天数，与自定义查询时间begin_time，end_time互斥
  --private_ip
    optional    string    query    服务器私有IP
  --public_ip
    optional    string    query    服务器公网IP
  --severity
    optional    string    query    威胁等级，包含如下:
      - Security ：安全
      - Low : 低危
      - Medium : 中危
      - High : 高危
      - Critical : 危急
  --severity_list
    optional    array<string>    query    威胁等级，包含如下:
      - Security ：安全
      - Low : 低危
      - Medium : 中危
      - High : 高危
      - Critical : 危急
  --tag_list
    optional    array<string>    query    事件标签列表，例如:["热点事件"]
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListEventType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListEventType --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "att_ck": "value",
    "attack_tag": "value",
    "begin_time": 1,
    "category": "value",
    "container_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "event_name": "value",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListEventType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].event_type_name
    string    大类别对应的名字:
      - malicious_software：恶意软件
      - "exploit_attack"：漏洞利用
      - "system_abnormal_behavior"：系统异常行为
      - "user_abnormal_behavior"：用户异常行为
      - "network_abnormal_access"：网络异常访问
      - "resource_recon"：资源侦查
      - "risk_audit"：风险审计
      - "information_destroy"：信息破坏
      - "denial_of_service"：拒绝服务攻击
      - "advanced_threat"：高级威胁
      - "extend"：其余未列出的，里面的类别显示到外层中
  data_list.[N].event_type_num
    integer    事件类别的总数量
  data_list.[N].event_type_list.[N].event_type
    integer    **参数解释**：
    事件类型
    **取值范围**：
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
      - 2006：XSS攻击
      - 2007：SQL注入
      - 2008：XML注入
      - 2009：代码注入
      - 2010：命令注入
      - 2011：命令执行
      - 2042：漏洞逃逸攻击
      - 2044：文件逃逸攻击
      - 2046：JNDI注入
      - 3008：容器进程异常
      - 3009：容器异常启动
      - 3016：高危系统调用
      - 3021：敏感文件访问
      - 3023：异常命令执行
      - 3025：可疑异常
      - 3038：系统日志删除
      - 3039：可疑命令执行
      - 3040：可疑进程运行
      - 3041：可疑进程文件访问
      - 3043：运行时异常行为
      - 3044：内核模块加载
      - 4016：用户账号变更
      - 5001：未知网络访问
      - 5003：异常外联行为
      - 5014：端口转发
      - 5015：可疑的下载请求
      - 5016：可疑的HTTP请求
      - 8005：目录遍历
      - 11001：高级威胁事件
      - 12001：进程注入
      - 12002：动态库注入进程
      - 12005：内存文件进程
      - 12006：vdso劫持
      - 12007：利用Windows工具攻击
      - 12008：注册表恶意注入
      - 60001：直接提示词注入
      - 60002：恶意指令与越狱
      - 61001：间接提示词注入
      - 61002：数据投毒与误导
      - 62001：工具反馈污染
      - 62002：工具描述/接口注入
      - 63001：越权操作攻击
      - 63002：资源耗尽攻击
      - 64001：未授权操作
      - 64002：权限提升尝试
      - 64003：角色访问违规
      - 64004：策略约束违规
      - 65001：未授权信息输出
      - 65002：API密钥/凭证泄露
      - 65003：内部业务数据泄露
      - 65004：策略约束违规输出
      - 65005：隐私信息泄露
      - 66001：智能体高危命令执行
      - 66002：智能体敏感文件访问
      - 67001：其他类告警
      - 68001：记忆投毒
      - 68002：RAG异常调用
      - 68003：工具参数注入
      - 68004：工具循环调用
      - 68005：上下文资源滥用
  data_list.[N].event_type_list.[N].event_num
    integer    事件数量
  data_list.[N].event_type_list.[N].status
    string    状态，目前包含如下2种。
      - locked ：加锁。
      - unlocked ：解锁。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "event_type_list": [
        {
          "event_num": 1,
          "event_type": 1001,
          "status": "unlocked"
        }
      ],
      "event_type_name": "malicious_software",
      "event_type_num": 1
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
