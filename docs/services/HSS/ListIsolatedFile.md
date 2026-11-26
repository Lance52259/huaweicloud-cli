# ListIsolatedFile

查询已隔离文件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/isolated-file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --asset_value
    optional    string    query    资产重要性，包含如下3种
      - important ：重要资产
      - common ：一般资产
      - test ：测试资产
  --begin_time
    optional    integer    query    自定义查询时间，开始时间
  --end_time
    optional    integer    query    自定义查询时间，结束时间
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --file_hash
    optional    string    query    文件hash，当前为sha256
  --file_path
    optional    string    query    文件路径
  --host_name
    optional    string    query    服务器名称
  --isolation_status
    optional    string    query    隔离状态，包含如下:
      - isolated：已隔离
      - restored：已恢复
      - isolating：已下发隔离任务
      - restoring：已下发恢复任务
  --last_days
    optional    integer    query    查询时间范围天数，与自定义查询时间begin_time，end_time互斥
  --limit
    optional    integer    query    每页显示个数
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --private_ip
    optional    string    query    服务器私有IP
  --public_ip
    optional    string    query    服务器公网IP
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListIsolatedFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListIsolatedFile --skeleton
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
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "file_hash": "value",
    "file_path": "value",
    "host_name": "value",
    "isolation_status": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListIsolatedFile --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].file_hash
    string    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_attr
    string    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  data_list.[N].isolation_status
    string    隔离状态，包含如下:
      - isolated : 已隔离
      - restored : 已恢复
      - isolating : 已下发隔离任务
      - restoring : 已下发恢复任务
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
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].update_time
    integer    更新时间，毫秒
  data_list.[N].agent_version
    string    agent版本
  data_list.[N].isolate_source
    string    隔离来源，包含如下:
      - event : 安全告警事件
      - antivirus : 病毒查杀
  data_list.[N].event_name
    string    **参数解释**：
    事件名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.event_id
    string    **参数解释**：
    事件ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].agent_event_info.event_class_id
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
  data_list.[N].agent_event_info.event_type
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
  data_list.[N].agent_event_info.event_name
    string    **参数解释**：
    事件名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.severity
    string    威胁等级，包含如下:
      - Security：安全
      - Low: 低危
      - Medium: 中危
      - High: 高危
      - Critical: 危急
  data_list.[N].agent_event_info.container_name
    string    **参数解释**：
    容器实例名称，只有容器类型的告警有
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.image_name
    string    **参数解释**：
    镜像名称，只有容器类型的告警有
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].agent_event_info.host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].agent_event_info.private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].agent_event_info.public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].agent_event_info.os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].agent_event_info.host_status
    string    服务器状态，包含如下4种。
      - ACTIVE ：运行中。
      - SHUTOFF ：关机。
      - BUILDING ：创建中。
      - ERROR ：故障。
  data_list.[N].agent_event_info.agent_status
    string    Agent状态，包含如下5种。
      - installed ：已安装。
      - not_installed ：未安装。
      - online ：在线。
      - offline ：离线。
      - install_failed ：安装失败。
      - installing ：安装中。
  data_list.[N].agent_event_info.protect_status
    string    防护状态，包含如下2种。
    - closed ：未防护。
    - opened ：防护中。
  data_list.[N].agent_event_info.asset_value
    string    资产重要性，包含如下4种
      - important ：重要资产
      - common ：一般资产
      - test ：测试资产
  data_list.[N].agent_event_info.attack_phase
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
  data_list.[N].agent_event_info.attack_tag
    string    **参数解释**：
    攻击标识
    **取值范围**：
    - attack_success：攻击成功
    - attack_attempt：攻击尝试
    - attack_blocked：攻击被阻断
    - abnormal_behavior：异常行为
    - collapsible_host：主机失陷
    - system_vulnerability：系统脆弱性
  data_list.[N].agent_event_info.occur_time
    integer    **参数解释**：
    发生时间，毫秒
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  data_list.[N].agent_event_info.recent_time
    integer    发生时间，毫秒
  data_list.[N].agent_event_info.handle_time
    integer    **参数解释**：
    处置时间，毫秒，已处理的告警才有
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].agent_event_info.handle_status
    string    **参数解释**：
    处理状态
    **取值范围**：
    - unhandled：未处理
    - handled：已处理
  data_list.[N].agent_event_info.handle_method
    string    **参数解释**：
    处理方式，已处理的告警才有
    **取值范围**：
    - mark_as_handled：手动处理
    - ignore：忽略
    - add_to_alarm_whitelist：加入告警白名单
    - add_to_login_whitelist：加入登录白名单
    - isolate_and_kill：隔离查杀
  data_list.[N].agent_event_info.handler
    string    **参数解释**：
    备注信息，已处理的告警才有
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.memo
    string    手动处理的备注
  data_list.[N].agent_event_info.operate_accept_list.[N]
    array<string>    支持的处理操作
  data_list.[N].agent_event_info.operate_detail_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  data_list.[N].agent_event_info.operate_detail_list.[N].process_pid
    integer    **参数解释**：
    进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].agent_event_info.operate_detail_list.[N].is_parent
    boolean    **参数解释**：
    是否是父进程
    **取值范围**：
    - true：是父进程
    - false：不是父进程
  data_list.[N].agent_event_info.operate_detail_list.[N].file_hash
    string    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.operate_detail_list.[N].file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.operate_detail_list.[N].file_attr
    string    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.operate_detail_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].agent_event_info.operate_detail_list.[N].login_ip
    string    **参数解释**：
    登录源IP
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.operate_detail_list.[N].login_user_name
    string    **参数解释**：
    登录用户名
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_event_info.operate_detail_list.[N].keyword
    string    告警事件关键字，仅用于告警白名单
  data_list.[N].agent_event_info.operate_detail_list.[N].hash
    string    告警事件hash，仅用于告警白名单
  data_list.[N].agent_event_info.forensic_info
    object    取证信息
  data_list.[N].agent_event_info.resource_info
    object    资源信息
  data_list.[N].agent_event_info.geo_info
    object    地理信息
  data_list.[N].agent_event_info.network_info
    object    网络信息
  data_list.[N].agent_event_info.app_info
    object    应用信息
  data_list.[N].agent_event_info.system_info
    object    系统信息
  data_list.[N].agent_event_info.malware_info
    object    恶意软件信息
  data_list.[N].agent_event_info.extend_info
    object    扩展信息
  data_list.[N].agent_event_info.recommendation
    string    处置建议
  data_list.[N].agent_event_info.att_ck
    string    att_ck 标识
  data_list.[N].agent_event_info.event_details
    string    事件简述信息
  data_list.[N].agent_event_info.confidence
    integer    置信度。当前只有情报和av类告警展示该字段。
  data_list.[N].agent_event_info.process_info_list
    object    进程信息列表
  data_list.[N].agent_event_info.user_info_list
    object    用户信息列表
  data_list.[N].agent_event_info.file_info_list
    object    文件信息列表
  data_list.[N].agent_event_info.registry_info_list
    object    注册表信息列表
  data_list.[N].agent_event_info.cluster_info
    object    注册表信息列表
  data_list.[N].agent_event_info.tag_list.[N]
    array<string>    标签列表
  data_list.[N].agent_event_info.description
    string    告警说明
  data_list.[N].agent_event_info.event_abstract
    string    告警摘要
  data_list.[N].agent_event_info.event_count
    integer    事件发生次数
  data_list.[N].agent_event_info.cluster_id
    string    集群id
  data_list.[N].antivirus_result_info.result_id
    string    病毒查杀结果ID
  data_list.[N].antivirus_result_info.malware_name
    string    **参数解释**：
    病毒名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].antivirus_result_info.file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].antivirus_result_info.file_hash
    string    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  data_list.[N].antivirus_result_info.file_size
    integer    **参数解释**:
    文件大小
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  data_list.[N].antivirus_result_info.file_owner
    string    **参数解释**：
    文件属性
    **取值范围**：
    字符长度0-64位
  data_list.[N].antivirus_result_info.file_attr
    string    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  data_list.[N].antivirus_result_info.file_ctime
    integer    文件创建时间
  data_list.[N].antivirus_result_info.file_mtime
    integer    **参数解释**：
    文件更新时间
    **取值范围**：
    非负长整数，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  data_list.[N].antivirus_result_info.update_time
    integer    更新时间，毫秒
  data_list.[N].antivirus_result_info.agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_event_info": {
        "att_ck": "影响破坏",
        "attack_phase": "installation",
        "attack_tag": "abnormal_behavior",
        "confidence": 90,
        "description": "恶意程序告警是指计算机安全软件或系统检测到您的计算机或网络中存在恶意软件威胁时发出的警告。恶意软件是指“malicioussoftware”（恶意软件）的简写形式，是一种计算机程序，它能够以多种途径感染合法用户的计算机并对其造成损害。恶意程序告警旨在提醒用户采取措施防范恶意软件威胁，保护计算机和网络安全。",
        "event_abstract": "主机 xxx 在 2025-01-21 11:42:00存在可疑恶意软件，置信度值： 中 ， 访问文件目录为 /root/Malware_Samples/Common-CVE/39d46a0cd60393e5571b720c915db30d。",
        "event_class_id": "av_1002",
        "event_count": 4,
        "event_id": "ac04***86-d7a9-11ef-9fd1-fa1****8dea",
        "event_name": "未分类恶意软件",
        "event_type": 1001,
        "file_info_list": {
          "file_hash": "32d62a995215243f******34e9891b1264e222e55d78",
          "file_path": "/root/******les/*****-CVE/39d46a0cd603*****db30d"
        },
        "handle_method": "isolate_and_kill",
        "handle_status": "handled",
        "handle_time": 1737512072882,
        "handler": "xxx",
        "host_id": "b44d***be-4c28-4bf3-8070-fde59***c6689",
        "host_name": "xxx",
        "malware_info": {
          "malware_family": "Generic",
          "severity": 0
        },
        "memo": "本次处理了2个告警，作为记录便于查看。",
        "occur_time": 1737430920000,
        "recent_time": 1737465583543,
        "recommendation": "对于恶意程序告警事件，给您提出如下建议：\n1、收到告警，请您先判断相关文件/进程是否是业务正常文件/进程，如果确认为业务正常进程，请选择相应告警事件，点击“处理”，选择\"忽略\"或“加入告警白名单”；\n2、收到告警，请您先判断相关文件/进程是否是业务正常文件/进程，如果确认为恶意文件/程序，请选择相应告警事件，点击“处理”，选择\"隔离查杀\"或手动进行病毒清理；\n3、如果恶意程序导致了您的数据丢失，且您开通了CBR服务，可以尝试从CBR服务备份中恢复数据；\n4、为了防止再次被入侵，您可以通过HSS服务风险预防-漏洞管理中修复漏洞；",
        "resource_info": {
          "agent_version": "3.2.15.10",
          "asset_value": "common",
          "cloud_id": "",
          "enterprise_project_id": "0",
          "host_id": "b4***1be-4c28-4bf3-8070-fde***6689",
          "host_ip": "192.168.0.***",
          "host_name": "xxx",
          "os_name": "HCE OS",
          "os_type": "Linux",
          "os_version": "2.0",
          "project_id": "84b5266c14ae489fa6549827f032dc62",
          "public_ip": "1**.93.10.***",
          "region_name": "cn-north-7",
          "vm_name": "xxx",
          "vm_uuid": "b4***1be-4c28-4bf3-8070-fde5***6689"
        },
        "severity": "High"
      },
      "agent_version": "3.2.15.10",
      "asset_value": "common",
      "event_name": "未分类恶意软件",
      "file_attr": "33261",
      "file_hash": "32d62a995215243********a611134e9891b1264e222e55d78",
      "file_path": "/root/***e_Samples/****-CVE/39d46a0*****20c915db30d",
      "host_id": "b44***1be-4c28-4bf3-8070-fde5****6689",
      "host_name": "xxx",
      "isolate_source": "event",
      "isolation_status": "isolated",
      "os_type": "Linux",
      "private_ip": "192.168.0.93",
      "public_ip": "100.93.10.247",
      "update_time": 1737512051632
    }
  ],
  "total_num": 1409
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
