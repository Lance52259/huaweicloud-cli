# ListSecurityEvents

查询安全告警事件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/events`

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
    字符长度0-128位
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**：
    事件类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机安全事件
    - container：容器安全事件
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**:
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
    optional    string    query    **参数解释**:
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
    optional    string    query    **参数解释**:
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
  --auto_block
    optional    boolean    query    **参数解释**：
    是否自动阻断告警
    **约束限制**：
    不涉及
    **取值范围**：
    - true：自动阻断告警
    - false：不自动阻断告警
    
    **默认取值**：
    不涉及
  --begin_time
    optional    string    query    **参数解释**：
    自定义查询时间，开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度13位
    **默认取值**：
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
  --end_time
    optional    string    query    **参数解释**：
    自定义查询时间，结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度13位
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
  --event_class_ids
    optional    array<string>    query    **参数解释**:
    事件标识
    **约束限制**:
    不涉及
    **取值范围**:
    - container_1001：容器命名空间
    - container_1002：容器开放端口
    - container_1003：容器安全选项
    - container_1004：容器挂载目录
    - containerescape_0001：容器高危系统调用
    - containerescape_0002：Shocker攻击
    - containerescape_0003：DirtCow攻击
    - containerescape_0004：容器文件逃逸攻击
    - dockerfile_001：用户自定义容器保护文件被修改
    - dockerfile_002：容器文件系统可执行文件被修改
    - dockerproc_001：容器进程异常事件上报
    - fileprotect_0001：文件提权
    - fileprotect_0002：关键文件变更
    - fileprotect_0003：关键文件路径变更
    - fileprotect_0004：文件/目录变更
    - av_1002：病毒
    - av_1003：蠕虫
    - av_1004：木马
    - av_1005：僵尸网络
    - av_1006：后门
    - av_1007：间谍软件
    - av_1008：恶意广告软件
    - av_1009：钓鱼
    - av_1010：Rootkit
    - av_1011：勒索软件
    - av_1012：黑客工具
    - av_1013：灰色软件
    - av_1015：Webshell
    - av_1016：挖矿软件
    - login_0001：尝试暴力破解
    - login_0002：爆破成功
    - login_1001：登录成功
    - login_1002：异地登录
    - login_1003：弱口令
    - malware_0001：shell变更事件上报
    - malware_0002：反弹shell事件上报
    - malware_1001：恶意程序
    - procdet_0001：进程异常行为检测
    - procdet_0002：进程提权
    - crontab_0001：crontab脚本提权
    - crontab_0002：恶意路径提权
    - procreport_0001：危险命令
    - user_1001：账号变更
    - user_1002：风险账号
    - vmescape_0001：虚拟机敏感命令执行
    - vmescape_0002：虚拟化进程访问敏感文件
    - vmescape_0003：虚拟机异常端口访问
    - webshell_0001：网站后门
    - network_1001：恶意挖矿
    - network_1002：对外DDoS攻击
    - network_1003：恶意扫描
    - network_1004：敏感区域攻击
    - ransomware_0001：勒索攻击
    - ransomware_0002：勒索攻击
    - ransomware_0003：勒索攻击
    - fileless_0001：进程注入
    - fileless_0002：动态库注入进程
    - fileless_0003：关键配置变更
    - fileless_0004：环境变量变更
    - fileless_0005：内存文件进程
    - fileless_0006：vdso劫持
    - crontab_1001：Crontab可疑任务
    - vul_exploit_0001：Redis漏洞利用攻击
    - vul_exploit_0002：Hadoop漏洞利用攻击
    - vul_exploit_0003：MySQL漏洞利用攻击
    - rootkit_0001：可疑rootkit文件
    - rootkit_0002：可疑内核模块
    - RASP_0004：上传Webshell
    - RASP_0018：无文件Webshell
    - blockexec_001：已知勒索攻击
    - hips_0001：Windows Defender防护被禁用
    - hips_0002：可疑的黑客工具
    - hips_0003：可疑的勒索加密行为
    - hips_0004：隐藏账号创建
    - hips_0005：读取用户密码凭据
    - hips_0006：可疑的SAM文件导出
    - hips_0007：可疑shadow copy删除操作
    - hips_0008：备份文件删除
    - hips_0009：可疑勒索病毒操作注册表
    - hips_0010：可疑的异常进程行为
    - hips_0011：可疑的扫描探测
    - hips_0012：可疑的勒索病毒脚本运行
    - hips_0013：可疑的挖矿命令执行
    - hips_0014：可疑的禁用windows安全中心
    - hips_0015：可疑的停止防火墙服务行为
    - hips_0016：可疑的系统自动恢复禁用
    - hips_0017：Office创建可执行文件
    - hips_0018：带宏Office文件异常创建
    - hips_0019：可疑的注册表操作
    - hips_0020：Confluence远程代码执行
    - hips_0021：MSDT远程代码执行
    - portscan_0001：通用端口扫描
    - portscan_0002：秘密端口扫描
    - k8s_1001：Kubernetes事件删除
    - k8s_1002：创建特权Pod
    - k8s_1003：Pod中使用交互式shell
    - k8s_1004：创建敏感目录Pod
    - k8s_1005：创建主机网络的Pod
    - k8s_1006：创建主机Pid空间的Pod
    - k8s_1007：普通pod访问APIserver认证失败
    - k8s_1008：普通Pod通过Curl访问APIServer
    - k8s_1009：系统管理空间执行exec
    - k8s_1010：系统管理空间创建Pod
    - k8s_1011：创建静态Pod
    - k8s_1012：创建DaemonSet
    - k8s_1013：创建集群计划任务
    - k8s_1014：Secrets操作
    - k8s_1015：枚举用户可执行的操作
    - k8s_1016：高权限RoleBinding或ClusterRoleBinding
    - k8s_1017：ServiceAccount创建
    - k8s_1018：创建Cronjob
    - k8s_1019：Pod中exec使用交互式shell
    - k8s_1020：无权限访问Apiserver
    - k8s_1021：使用curl访问APIServer
    - k8s_1022：Ingress漏洞
    - k8s_1023：中间人攻击
    - k8s_1024：蠕虫挖矿木马
    - k8s_1025：K8s事件删除
    - k8s_1026：SelfSubjectRulesReview场景
    - imgblock_0001：镜像白名单阻断
    - imgblock_0002：镜像黑名单阻断
    - imgblock_0003：镜像标签白名单阻断
    - imgblock_0004：镜像标签黑名单阻断
    - imgblock_0005：创建容器白名单阻断
    - imgblock_0006：创建容器黑名单阻断
    - imgblock_0007：容器mount proc阻断
    - imgblock_0008：容器seccomp unconfined阻断
    - imgblock_0009：容器特权阻断
    - imgblock_0010：容器capabilities阻断
    
    **默认取值**:
    不涉及
  --event_name
    optional    string    query    **参数解释**：
    告警名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --event_types
    optional    array<integer>    query    **参数解释**：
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
  --handle_status
    optional    string    query    **参数解释**:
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
    字符长度0-64位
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
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    最小值10，最大值1000
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量，指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**：
    服务器私有IP
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --public_ip
    optional    string    query    **参数解释**：
    服务器公网IP
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --severity
    optional    string    query    **参数解释**:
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
    optional    array<string>    query    **参数解释**:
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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListSecurityEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSecurityEvents --skeleton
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
    "auto_block": true,
    "begin_time": "value",
    "category": "value",
    "container_name": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "event_class_ids": [
      "value1"
    ],
    "event_name": "value",
    "event_types": [
      "value1"
    ],
    "handle_status": "value",
    "host_id": "value",
    "host_name": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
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
hcloud HSS ListSecurityEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    告警事件总数
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].event_id
    string    **参数解释**：
    事件ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].event_class_id
    string    **参数解释**：
    事件分类
    **取值范围**：
      - container_1001：容器命名空间
      - container_1002：容器开放端口
      - container_1003：容器安全选项
      - container_1004：容器挂载目录
      - containerescape_0001：容器高危系统调用
      - containerescape_0002：Shocker攻击
      - containerescape_0003：DirtCow攻击
      - containerescape_0004：容器文件逃逸攻击
      - dockerfile_001：用户自定义容器保护文件被修改
      - dockerfile_002：容器文件系统可执行文件被修改
      - dockerproc_001：容器进程异常事件上报
      - fileprotect_0001：文件提权
      - fileprotect_0002：关键文件变更
      - fileprotect_0003：关键文件路径变更
      - fileprotect_0004：文件/目录变更
      - av_1002：病毒
      - av_1003：蠕虫
      - av_1004：木马
      - av_1005：僵尸网络
      - av_1006：后门
      - av_1007：间谍软件
      - av_1008：恶意广告软件
      - av_1009：钓鱼
      - av_1010：Rootkit
      - av_1011：勒索软件
      - av_1012：黑客工具
      - av_1013：灰色软件
      - av_1015：Webshell
      - av_1016：挖矿软件
      - login_0001：尝试暴力破解
      - login_0002：爆破成功
      - login_1001：登录成功
      - login_1002：异地登录
      - login_1003：弱口令
      - malware_0001：shell变更事件上报
      - malware_0002：反弹shell事件上报
      - malware_1001：恶意程序
      - procdet_0001：进程异常行为检测
      - procdet_0002：进程提权
      - procreport_0001：危险命令
      - user_1001：账号变更
      - user_1002：风险账号
      - vmescape_0001：虚拟机敏感命令执行
      - vmescape_0002：虚拟化进程访问敏感文件
      - vmescape_0003：虚拟机异常端口访问
      - webshell_0001：网站后门
      - network_1001：恶意挖矿
      - network_1002：对外DDoS攻击
      - network_1003：恶意扫描
      - network_1004：敏感区域攻击
      - ransomware_0001：勒索攻击
      - ransomware_0002：勒索攻击
      - ransomware_0003：勒索攻击
      - fileless_0001：进程注入
      - fileless_0002：动态库注入进程
      - fileless_0003：关键配置变更
      - fileless_0004：环境变量变更
      - fileless_0005：内存文件进程
      - fileless_0006：vdso劫持
      - crontab_1001：Crontab可疑任务
      - vul_exploit_0001：Redis漏洞利用攻击
      - vul_exploit_0002：Hadoop漏洞利用攻击
      - vul_exploit_0003：MySQL漏洞利用攻击
      - rootkit_0001：可疑rootkit文件
      - rootkit_0002：可疑内核模块
      - RASP_0004：上传Webshell
      - RASP_0018：无文件Webshell
      - blockexec_001：已知勒索攻击
      - hips_0001：Windows Defender防护被禁用
      - hips_0002：可疑的黑客工具
      - hips_0003：可疑的勒索加密行为
      - hips_0004：隐藏账号创建
      - hips_0005：读取用户密码凭据
      - hips_0006：可疑的SAM文件导出
      - hips_0007：可疑shadow copy删除操作
      - hips_0008：备份文件删除
      - hips_0009：可疑勒索病毒操作注册表
      - hips_0010：可疑的异常进程行为
      - hips_0011：可疑的扫描探测
      - hips_0012：可疑的勒索病毒脚本运行
      - hips_0013：可疑的挖矿命令执行
      - hips_0014：可疑的禁用windows安全中心
      - hips_0015：可疑的停止防火墙服务行为
      - hips_0016：可疑的系统自动恢复禁用
      - hips_0017：Office创建可执行文件
      - hips_0018：带宏Office文件异常创建
      - hips_0019：可疑的注册表操作
      - hips_0020：Confluence远程代码执行
      - hips_0021：MSDT远程代码执行
      - portscan_0001：通用端口扫描
      - portscan_0002：秘密端口扫描
      - k8s_1001：Kubernetes事件删除
      - k8s_1002：创建特权Pod
      - k8s_1003：Pod中使用交互式shell
      - k8s_1004：创建敏感目录Pod
      - k8s_1005：创建主机网络的Pod
      - k8s_1006：创建主机Pid空间的Pod
      - k8s_1007：普通pod访问APIserver认证失败
      - k8s_1008：普通Pod通过Curl访问APIServer
      - k8s_1009：系统管理空间执行exec
      - k8s_1010：系统管理空间创建Pod
      - k8s_1011：创建静态Pod
      - k8s_1012：创建DaemonSet
      - k8s_1013：创建集群计划任务
      - k8s_1014：Secrets操作
      - k8s_1015：枚举用户可执行的操作
      - k8s_1016：高权限RoleBinding或ClusterRoleBinding
      - k8s_1017：ServiceAccount创建
      - k8s_1018：创建Cronjob
      - k8s_1019：Pod中exec使用交互式shell
      - k8s_1020：无权限访问Apiserver
      - k8s_1021：使用curl访问APIServer
      - k8s_1022：Ingress漏洞
      - k8s_1023：中间人攻击
      - k8s_1024：蠕虫挖矿木马
      - k8s_1025：K8s事件删除
      - k8s_1026：SelfSubjectRulesReview场景
      - imgblock_0001：镜像白名单阻断
      - imgblock_0002：镜像黑名单阻断
      - imgblock_0003：镜像标签白名单阻断
      - imgblock_0004：镜像标签黑名单阻断
      - imgblock_0005：创建容器白名单阻断
      - imgblock_0006：创建容器黑名单阻断
      - imgblock_0007：容器mount proc阻断
      - imgblock_0008：容器seccomp unconfined阻断
      - imgblock_0009：容器特权阻断
      - imgblock_0010：容器capabilities阻断
  data_list.[N].event_type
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
  data_list.[N].event_name
    string    **参数解释**：
    事件名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].severity
    string    威胁等级，包含如下:
      - Security：安全
      - Low: 低危
      - Medium: 中危
      - High: 高危
      - Critical: 危急
  data_list.[N].container_name
    string    **参数解释**：
    容器实例名称，只有容器类型的告警有
    **取值范围**：
    字符长度1-256位
  data_list.[N].image_name
    string    **参数解释**：
    镜像名称，只有容器类型的告警有
    **取值范围**：
    字符长度1-256位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].host_status
    string    **参数解释**：
    服务器状态
    **取值范围**：
    - ACTIVE：运行中
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**：
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
  data_list.[N].protect_status
    string    **参数解释**：
    防护状态
    **取值范围**：
    - closed：未防护
    - opened：防护中
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].attack_phase
    string    **参数解释**：
    攻击阶段
    **取值范围**：
    - reconnaissance：侦查跟踪
    - weaponization：武器构建
    - delivery：载荷投递
    - exploit：漏洞利用
    - installation：安装植入
    - command_and_control：命令与控制
    - actions：目标达成
  data_list.[N].attack_tag
    string    **参数解释**：
    攻击标识
    **取值范围**：
    - attack_success：攻击成功
    - attack_attempt：攻击尝试
    - attack_blocked：攻击被阻断
    - abnormal_behavior：异常行为
    - collapsible_host：主机失陷
    - system_vulnerability：系统脆弱性
  data_list.[N].occur_time
    integer    **参数解释**：
    发生时间，毫秒
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  data_list.[N].handle_time
    integer    **参数解释**：
    处置时间，毫秒，已处理的告警才有
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].handle_status
    string    **参数解释**：
    处理状态
    **取值范围**：
    - unhandled：未处理
    - handled：已处理
  data_list.[N].handle_method
    string    **参数解释**：
    处理方式，已处理的告警才有
    **取值范围**：
    - mark_as_handled：手动处理
    - ignore：忽略
    - add_to_alarm_whitelist：加入告警白名单
    - add_to_login_whitelist：加入登录白名单
    - isolate_and_kill：隔离查杀
  data_list.[N].handler
    string    **参数解释**：
    备注信息，已处理的告警才有
    **取值范围**：
    字符长度1-256位
  data_list.[N].operate_accept_list.[N]
    array<string>    **参数解释**：
    处理方式
    **取值范围**：
    - mark_as_handled：手动处理
    - ignore：忽略
    - add_to_alarm_whitelist：加入告警白名单
    - add_to_login_whitelist：加入登录白名单
    - isolate_and_kill：隔离查杀
    - unhandle：取消手动处理
    - do_not_ignore：取消忽略
    - remove_from_alarm_whitelist：删除告警白名单
    - remove_from_login_whitelist：删除登录白名单
    - do_not_isolate_or_kill：取消隔离查杀
  data_list.[N].operate_detail_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  data_list.[N].operate_detail_list.[N].process_pid
    integer    **参数解释**：
    进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].operate_detail_list.[N].is_parent
    boolean    **参数解释**：
    是否是父进程
    **取值范围**：
    - true：是父进程
    - false：不是父进程
  data_list.[N].operate_detail_list.[N].file_hash
    string    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  data_list.[N].operate_detail_list.[N].file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].operate_detail_list.[N].file_attr
    string    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  data_list.[N].operate_detail_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].operate_detail_list.[N].login_ip
    string    **参数解释**：
    登录源IP
    **取值范围**：
    字符长度1-256位
  data_list.[N].operate_detail_list.[N].login_user_name
    string    **参数解释**：
    登录用户名
    **取值范围**：
    字符长度1-256位
  data_list.[N].operate_detail_list.[N].keyword
    string    告警事件关键字，仅用于告警白名单
  data_list.[N].operate_detail_list.[N].hash
    string    告警事件hash，仅用于告警白名单
  data_list.[N].forensic_info
    object    取证信息，json格式
  data_list.[N].resource_info.domain_id
    string    **参数解释**：
    租户账号ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.project_id
    string    **参数解释**：
    项目ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.enterprise_project_id
    string    **参数解释**：
    企业项目ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.region_name
    string    **参数解释**：
    Region名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.vpc_id
    string    **参数解释**：
    VPC ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.cloud_id
    string    **参数解释**：
    云主机ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.vm_name
    string    **参数解释**：
    虚拟机名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.vm_uuid
    string    **参数解释**：
    虚拟机UUID，即主机ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.container_status
    string    **参数解释**：
    容器状态
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.pod_uid
    string    **参数解释**：
    pod uid
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.pod_name
    string    **参数解释**：
    pod name
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.namespace
    string    **参数解释**：
    namespace
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.image_id
    string    **参数解释**：
    镜像ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.host_attr
    string    **参数解释**：
    主机属性
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.service
    string    **参数解释**：
    业务服务
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.micro_service
    string    **参数解释**：
    微服务
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.sys_arch
    string    **参数解释**：
    系统CPU架构
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.os_bit
    string    **参数解释**：
    操作系统位数
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.os_name
    string    **参数解释**：
    操作系统名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.os_version
    string    **参数解释**：
    操作系统版本
    **取值范围**：
    字符长度1-256位
  data_list.[N].geo_info
    object    地理位置信息，json格式
  data_list.[N].malware_info
    object    恶意软件信息，json格式
  data_list.[N].network_info
    object    网络信息，json格式
  data_list.[N].app_info
    object    应用信息，json格式
  data_list.[N].system_info
    object    系统信息，json格式
  data_list.[N].extend_info
    object    事件扩展信息，json格式
  data_list.[N].recommendation
    string    **参数解释**：
    处置建议
    **取值范围**：
    字符长度1-256位
  data_list.[N].description
    string    **参数解释**：
    告警说明
    **取值范围**：
    字符长度0-1024位
  data_list.[N].event_abstract
    string    **参数解释**：
    告警摘要
    **取值范围**：
    字符长度0-512位
  data_list.[N].process_info_list.[N].process_name
    string    **参数解释**：
    进程名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_path
    string    **参数解释**：
    进程文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_pid
    integer    **参数解释**：
    进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].process_uid
    integer    **参数解释**：
    进程用户ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].process_username
    string    **参数解释**：
    运行进程的用户名
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_cmdline
    string    **参数解释**：
    进程文件命令行
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_filename
    string    **参数解释**：
    进程文件名
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_start_time
    integer    **参数解释**：
    进程启动时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].process_info_list.[N].process_gid
    integer    **参数解释**：
    进程组ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].process_egid
    integer    **参数解释**：
    进程有效组ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].process_euid
    integer    **参数解释**：
    进程有效用户ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].ancestor_process_path
    string    **参数解释**：
    祖父进程文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].ancestor_process_pid
    integer    **参数解释**：
    祖父进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].ancestor_process_cmdline
    string    **参数解释**：
    祖父进程文件命令行
    **取值范围**：
    字符长度1-512位
  data_list.[N].process_info_list.[N].parent_process_name
    string    **参数解释**：
    父进程名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].parent_process_path
    string    **参数解释**：
    父进程文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].parent_process_pid
    integer    **参数解释**：
    父进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].parent_process_uid
    integer    **参数解释**：
    父进程用户ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].parent_process_cmdline
    string    **参数解释**：
    父进程文件命令行
    **取值范围**：
    字符长度1-512位
  data_list.[N].process_info_list.[N].parent_process_filename
    string    **参数解释**：
    父进程文件名
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].parent_process_start_time
    integer    **参数解释**：
    父进程启动时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].process_info_list.[N].parent_process_gid
    integer    **参数解释**：
    父进程组ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].parent_process_egid
    integer    **参数解释**：
    父进程有效组ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].parent_process_euid
    integer    **参数解释**：
    父进程有效用户ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].child_process_name
    string    **参数解释**：
    子进程名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].child_process_path
    string    **参数解释**：
    子进程文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].child_process_pid
    integer    **参数解释**：
    子进程id
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].child_process_uid
    integer    **参数解释**：
    子进程用户id
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].child_process_cmdline
    string    **参数解释**：
    子进程文件命令行
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].child_process_filename
    string    **参数解释**：
    子进程文件名
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].child_process_start_time
    integer    **参数解释**：
    子进程启动时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].process_info_list.[N].child_process_gid
    integer    **参数解释**：
    子进程组ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].child_process_egid
    integer    **参数解释**：
    子进程有效组ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].child_process_euid
    integer    **参数解释**：
    子进程有效用户ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info_list.[N].virt_cmd
    string    **参数解释**：
    虚拟化命令
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].virt_process_name
    string    **参数解释**：
    虚拟化进程名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].escape_mode
    string    **参数解释**：
    逃逸方式
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].escape_cmd
    string    **参数解释**：
    逃逸后执行的命令
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_hash
    string    **参数解释**：
    进程启动文件hash
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].process_file_hash
    string    **参数解释**：
    进程文件hash
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].parent_process_file_hash
    string    **参数解释**：
    父进程文件hash
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info_list.[N].block
    integer    是否阻断成功，1阻断成功 0阻断失败
  data_list.[N].user_info_list.[N].user_id
    integer    **参数解释**：
    用户uid
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].user_gid
    integer    **参数解释**：
    用户gid
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].user_name
    string    **参数解释**：
    用户名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].user_info_list.[N].user_group_name
    string    **参数解释**：
    用户组名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].user_info_list.[N].user_home_dir
    string    **参数解释**：
    用户home目录
    **取值范围**：
    字符长度1-256位
  data_list.[N].user_info_list.[N].login_ip
    string    **参数解释**：
    用户登录IP
    **取值范围**：
    字符长度1-256位
  data_list.[N].user_info_list.[N].service_type
    string    **参数解释**：
    服务类型
    **取值范围**：
    - system：系统
    - mysql：数据库
    - redis：Redis
  data_list.[N].user_info_list.[N].service_port
    integer    **参数解释**：
    登录服务端口
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].login_mode
    integer    **参数解释**：
    登录方式
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].login_last_time
    integer    **参数解释**：
    用户最后一次登录时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].user_info_list.[N].login_fail_count
    integer    **参数解释**：
    用户登录失败次数
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].pwd_hash
    string    **参数解释**：
    口令hash
    **取值范围**：
    字符长度1-256位
  data_list.[N].user_info_list.[N].pwd_with_fuzzing
    string    **参数解释**：
    匿名化处理后的口令
    **取值范围**：
    字符长度1-256位
  data_list.[N].user_info_list.[N].pwd_used_days
    integer    **参数解释**：
    密码使用的天数
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].pwd_min_days
    integer    **参数解释**：
    口令的最短有效期限
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].pwd_max_days
    integer    **参数解释**：
    口令的最长有效期限
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].user_info_list.[N].pwd_warn_left_days
    integer    **参数解释**：
    口令无效时提前告警天数
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].file_info_list.[N].file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_alias
    string    **参数解释**：
    文件别名
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_size
    integer    **参数解释**：
    文件大小
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].file_info_list.[N].file_mtime
    integer    **参数解释**：
    文件最后一次修改时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].file_info_list.[N].file_atime
    integer    **参数解释**：
    文件最后一次访问时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].file_info_list.[N].file_ctime
    integer    **参数解释**：
    文件最后一次状态改变时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].file_info_list.[N].file_hash
    string    **参数解释**：
    文件hash,当前为sha256
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_md5
    string    **参数解释**：
    文件md5
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_sha256
    string    **参数解释**：
    文件sha256
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_type
    string    **参数解释**：
    文件类型
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_content
    string    **参数解释**：
    文件内容
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_attr
    string    **参数解释**：
    文件属性
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_operation
    integer    **参数解释**：
    文件操作类型
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].file_info_list.[N].file_action
    string    **参数解释**：
    文件动作
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_change_attr
    string    **参数解释**：
    变更前后的属性
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_new_path
    string    **参数解释**：
    新文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_desc
    string    **参数解释**：
    文件描述
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].file_key_word
    string    **参数解释**：
    文件关键字
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].is_dir
    boolean    **参数解释**：
    是否目录
    **取值范围**：
    - true：是目录
    - false：不是目录
  data_list.[N].file_info_list.[N].fd_info
    string    **参数解释**：
    文件句柄信息
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info_list.[N].fd_count
    integer    **参数解释**：
    文件句柄数量
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].event_details
    string    **参数解释**：
    事件信息的简述
    **取值范围**：
    字符长度0-204800位
  data_list.[N].tag_list.[N]
    array<string>    标签列表
  data_list.[N].event_count
    integer    **参数解释**：
    事件发生次数
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].operate_type
    string    **参数解释**：
    操作类型
    **取值范围**：
    - add ：创建。
    - delete ：删除。
    - change_attribute ： 修改文件属性。
    - modify ：修改文件内容。
    - move ：移动。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "asset_value": "common",
      "attack_phase": "exploit",
      "attack_tag": "abnormal_behavior",
      "description": "",
      "event_abstract": "",
      "event_class_id": "login_1002",
      "event_details": "file_path:/root/test",
      "event_id": "d8a12cf7-6a43-4cd6-92b4-aabf1e917",
      "event_name": "different locations",
      "event_type": 4004,
      "extend_info": {
        "region_name": ""
      },
      "forensic_info": {
        "city": "兰州市",
        "city_id": 3110,
        "country": "中国",
        "ip": "127.0.0.1",
        "sub_division": "甘肃省",
        "user": "zhangsan"
      },
      "handle_status": "unhandled",
      "host_name": "xxx",
      "host_status": "ACTIVE",
      "occur_time": 1661593036627,
      "operate_accept_list": [
        "ignore"
      ],
      "operate_detail_list": [
        {
          "agent_id": "c9bed5397db449ebdfba15e85fcfc36accee125c68954daf5cab0528bab59bd8",
          "file_attr": "33261",
          "file_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "file_path": "/usr/test",
          "hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "is_parent": false,
          "keyword": "file_path=/usr/test",
          "login_ip": "127.0.0.1",
          "login_user_name": "root",
          "private_ip": "127.0.0.2",
          "process_pid": 3123
        }
      ],
      "os_type": "Linux",
      "private_ip": "127.0.0.1",
      "process_info_list": [
        {
          "ancestor_process_cmdline": "/bin/bash",
          "ancestor_process_path": "/usr/bin/bash",
          "ancestor_process_pid": 372612,
          "block": 0,
          "child_process_cmdline": "/bin/bash",
          "child_process_egid": 10000,
          "child_process_euid": 10000,
          "child_process_filename": "test",
          "child_process_gid": 10000,
          "child_process_name": "test",
          "child_process_path": "/usr/bin/bash",
          "child_process_pid": 372612,
          "child_process_start_time": 1661593024,
          "child_process_uid": 10000,
          "escape_cmd": "/bin/bash",
          "escape_mode": "0",
          "parent_process_cmdline": "/bin/bash",
          "parent_process_egid": 10000,
          "parent_process_euid": 10000,
          "parent_process_file_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "parent_process_filename": "test",
          "parent_process_gid": 10000,
          "parent_process_name": "test",
          "parent_process_path": "/usr/bin/bash",
          "parent_process_pid": 372612,
          "parent_process_start_time": 1661593024,
          "parent_process_uid": 10000,
          "process_cmdline": "/bin/bash",
          "process_egid": 10000,
          "process_euid": 10000,
          "process_file_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "process_filename": "test",
          "process_gid": 10000,
          "process_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "process_name": "test",
          "process_path": "/root/test",
          "process_pid": 372612,
          "process_start_time": 1661593024,
          "process_uid": 10000,
          "process_username": "root",
          "virt_cmd": "/bin/bash",
          "virt_process_name": "test"
        }
      ],
      "protect_status": "opened",
      "resource_info": {
        "cloud_id": "",
        "cluster_id": "",
        "cluster_name": "",
        "container_id": "",
        "container_status": "running / terminated",
        "enterprise_project_id": "0",
        "image_id": "",
        "namespace": "",
        "os_type": "Linux",
        "os_version": "2.5",
        "pod_name": "",
        "pod_uid": "",
        "project_id": "",
        "region_name": "",
        "vm_name": "",
        "vm_uuid": "71a15ecc"
      },
      "severity": "Medium",
      "tag_list": [
        "热点事件"
      ],
      "user_info_list": [
        {
          "login_fail_count": 0,
          "login_ip": "",
          "login_last_time": 1661593024,
          "login_mode": 0,
          "service_port": 22,
          "service_type": "redis",
          "user_name": "zhangsan"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
