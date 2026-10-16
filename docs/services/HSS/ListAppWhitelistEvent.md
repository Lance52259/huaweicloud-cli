# ListAppWhitelistEvent

查询进程白名单可疑进程。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/app/event`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --begin_time
    required    integer    query    自定义查询时间，开始时间
  --end_time
    required    integer    query    自定义查询时间，结束时间
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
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
  --handle_status
    optional    string    query    **参数解释**：
    是否已处理
    **约束限制**:
    不涉及
    **取值范围**:
    - handled：已处理
    - unhandled：未处理
    
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --last_days
    optional    integer    query    **参数解释**:
    查询时间范围天数，与自定义查询时间begin_time，end_time互斥
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值30
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAppWhitelistEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAppWhitelistEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "handle_status": "value",
    "host_ip": "value",
    "host_name": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListAppWhitelistEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
    integer    事件类型，包含如下:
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
  data_list.[N].event_name
    string    事件名称
      - "white list alert malicious process"
      - "white list alert suspicious process"
  data_list.[N].severity
    string    威胁等级，包含如下:
      - Security：安全
      - Low: 低危
      - Medium: 中危
      - High: 高危
      - Critical: 危急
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
    处理状态
    **约束限制**:
    不涉及
    **取值范围**:
    - mark_as_trust：标记为可信
    - mark_as_suspicious：标记为可疑
    - isolate_and_kill：隔离查杀
    
    **默认取值**:
    不涉及
  data_list.[N].operate_accept_list.[N]
    array<string>    处理方式，包含如下2种。
      - isolate_and_kill：隔离查杀。
      - do_not_isolate_or_kill：取消隔离查杀。
      - mark_as_trust：标记可信。
      - mark_as_suspicious：标记可疑。
      - unmark：取消标记。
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
  data_list.[N].resource_info.domain_id
    string    **参数解释**：
    租户账号ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.project_id
    string    项目ID
  data_list.[N].resource_info.enterprise_project_id
    string    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  data_list.[N].resource_info.region_name
    string    Region ID
  data_list.[N].resource_info.vpc_id
    string    **参数解释**：
    VPC ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.cloud_id
    string    **参数解释**：
    云主机ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.vm_name
    string    **参数解释**：
    虚拟机名称
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.vm_uuid
    string    **参数解释**：
    虚拟机UUID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].resource_info.image_id
    string    **参数解释**：
    镜像ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.image_name
    string    **参数解释**：
    镜像名称，只有容器类型的告警有
    **取值范围**：
    字符长度1-256位
  data_list.[N].resource_info.host_attr
    string    **参数解释**：
    主机属性
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.service
    string    **参数解释**：
    业务服务
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.micro_service
    string    **参数解释**：
    微服务
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.sys_arch
    string    **参数解释**：
    系统CPU架构
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.os_bit
    string    **参数解释**：
    操作系统位数
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].resource_info.os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].resource_info.host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].resource_info.host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].resource_info.public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].resource_info.host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.pod_uid
    string    **参数解释**：
    pod uid
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.pod_name
    string    **参数解释**：
    pod name
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.namespace
    string    **参数解释**：
    名称空间
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.cluster_id
    string    集群ID
  data_list.[N].resource_info.cluster_name
    string    **参数解释**:
    集群名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  data_list.[N].resource_info.asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].resource_info.container_status
    string    容器状态
  data_list.[N].resource_info.os_version
    string    **参数解释**：
    系统版本号
    **取值范围**：
    字符长度0-64位
  data_list.[N].resource_info.agent_version
    string    agent版本
  data_list.[N].recommendation
    string    **参数解释**:
    处置建议
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及
  data_list.[N].process_info.[N].process_name
    string    **参数解释**：
    进程名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].process_info.[N].process_path
    string    **参数解释**：
    进程路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_info.[N].process_pid
    integer    **参数解释**：
    进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].process_uid
    integer    **参数解释**：
    进程名称
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].process_username
    string    **参数解释**：
    运行进程的用户名
    **取值范围**：
    字符长度1-128位
  data_list.[N].process_info.[N].process_cmdline
    string    **参数解释**：
    进程命令行
    **约束限制**：
    不涉及
  data_list.[N].process_info.[N].process_filename
    string    **参数解释**：
    进程文件名
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].process_start_time
    integer    **参数解释**:
    进程启动时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].process_info.[N].process_gid
    integer    **参数解释**:
    进程组ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].process_egid
    integer    **参数解释**:
    进程有效组ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].process_euid
    integer    **参数解释**:
    进程有效用户ID
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].process_info.[N].parent_process_name
    string    **参数解释**：
    父进程名称
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].parent_process_path
    string    **参数解释**：
    父进程文件路径
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].parent_process_pid
    integer    **参数解释**:
    父进程id
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].parent_process_uid
    integer    **参数解释**:
    父进程用户id
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].parent_process_cmdline
    string    **参数解释**：
    父进程文件命令行
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].parent_process_filename
    string    **参数解释**：
    父进程文件名
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].parent_process_start_time
    integer    **参数解释**:
    父进程启动时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].process_info.[N].parent_process_gid
    integer    **参数解释**:
    父进程组ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].parent_process_egid
    integer    **参数解释**:
    父进程有效组ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].parent_process_euid
    integer    **参数解释**:
    父进程有效用户ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].child_process_name
    string    **参数解释**：
    子进程名称
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].child_process_path
    string    **参数解释**：
    子进程文件路径
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].child_process_pid
    integer    **参数解释**:
    子进程id
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].child_process_uid
    integer    **参数解释**:
    子进程用户id
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].child_process_cmdline
    string    **参数解释**：
    子进程文件命令行
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].child_process_filename
    string    **参数解释**：
    子进程文件名
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].child_process_start_time
    integer    **参数解释**:
    子进程启动时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].process_info.[N].child_process_gid
    integer    **参数解释**:
    子进程组ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].child_process_egid
    integer    **参数解释**:
    子进程有效组ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].child_process_euid
    integer    **参数解释**:
    子进程有效用户ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_info.[N].virt_cmd
    string    **参数解释**：
    虚拟化命令
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].virt_process_name
    string    **参数解释**：
    虚拟化进程名称
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].escape_mode
    string    **参数解释**：
    逃逸方式
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].escape_cmd
    string    **参数解释**：
    逃逸后执行的命令
    **取值范围**：
    字符长度1-128位
  data_list.[N].process_info.[N].process_hash
    string    **参数解释**：
    进程启动文件hash
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].mode
    string    **参数解释**：
    文件属性
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].rule
    integer    **参数解释**：
    规则
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].score
    integer    **参数解释**：
    分数
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].process_file_hash
    string    **参数解释**：
    进程文件hash
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].parent_process_file_hash
    string    **参数解释**：
    父进程文件hash
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].ancestor_process_pid
    integer    **参数解释**:
    祖父进程id
    **取值范围**:
    最小值1，最大值2147483647
  data_list.[N].process_info.[N].ancestor_process_cmdline
    string    **参数解释**：
    祖父进程命令行
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].ancestor_process_path
    string    **参数解释**：
    祖父进程路径
    **取值范围**：
    字符长度1-64位
  data_list.[N].process_info.[N].operate_type
    integer    **参数解释**:
    操作类型
    **取值范围**:
    最小值1，最大值2147483647
  data_list.[N].process_info.[N].session_id
    integer    **参数解释**:
    会话id
    **取值范围**:
    最小值1，最大值2147483647
  data_list.[N].policy_id
    string    策略ID
  data_list.[N].policy_name
    string    策略名称
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].host_status
    string    **参数解释**：
    主机状态
    **取值范围**:
    - ACTIVE：正在运行
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**:
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
    - not_online：不在线的（除了在线以外的所有状态，仅作为查询条件）
  data_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
     - closed ：关闭
     - opened ：开启
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "attack_phase": "installation",
      "attack_tag": "abnormal_behavior",
      "event_class_id": "fileprotect_0001",
      "event_id": "4517fc****-a0ad-11ef-9ac9-********",
      "event_name": "Untrusted process running",
      "event_type": 3002,
      "handle_status": "unhandled",
      "host_id": "4517fc**-be4f-4cbe-9467-******",
      "occur_time": 1731385152000,
      "operate_accept_list": [
        "add_to_app_whitelist"
      ],
      "operate_detail_list": [
        {
          "agent_id": "3ed2e2aa24b******1231324********8c28f59cae2780e7bf6adf4e",
          "file_path": "/usr/bin/login",
          "process_pid": 1549
        }
      ],
      "process_info": [
        {
          "parent_process_cmdline": "/usr/lib/systemd/systemd",
          "parent_process_name": "systemd",
          "parent_process_path": "/usr/lib/systemd/systemd",
          "parent_process_pid": 1,
          "process_cmdline": "login -- root",
          "process_file_hash": "d0364db3f6****d969c4475705d57154df518d0560****21abd34ca",
          "process_filename": "login",
          "process_name": "login",
          "process_path": "/usr/bin/login",
          "process_pid": 1549,
          "process_start_time": 1719820957,
          "process_uid": 0
        }
      ],
      "resource_info": {
        "asset_value": "common",
        "cloud_id": "test1",
        "enterprise_project_id": "0",
        "host_id": "2c9****09-be4f-4cbe-9467-73b****8e48f",
        "host_ip": "192.168.0.178",
        "host_name": "ecs-hce",
        "os_name": "HCE",
        "os_type": "Linux",
        "os_version": "2.0",
        "project_id": "84b52****e489fa6549888832dc62",
        "public_ip": "100.93.9.43",
        "region_name": "cn-north-7",
        "vm_name": "ecs-hce",
        "vm_uuid": "2c****e09-be4f-4cbe-9467-73b80****e48f"
      },
      "severity": "High"
    }
  ],
  "total_num": 4715
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
