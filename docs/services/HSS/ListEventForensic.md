# ListEventForensic

查询具体事件的调查取证信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/forensic`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    required    string    query    **参数解释**：
    事件编号
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --occur_time
    required    integer    query    **参数解释**：
    事件发生时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --category
    optional    string    query    **参数解释**:
    事件类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机安全事件
    - container：容器安全事件
    - serverless：serverless场景安全事件
    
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
  --event_type
    optional    integer    query    **参数解释**：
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListEventForensic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListEventForensic --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "event_id": "value",
    "event_type": 1,
    "occur_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListEventForensic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event_type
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
  event_class_id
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
    - hips_0017：Office 创建可执行文件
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
    - honeypot_0001：可疑的蜜罐异常访问
  support_download_file
    boolean    **参数解释**：
    是否支持告警源文件下载
    **取值范围**：
    - true：支持
    - false：不支持
  malware_file_hash
    string    **参数解释**：
    恶意文件的hash,当前为sha256
    **取值范围**：
    不涉及
  event_forensic_info.occur_time
    integer    **参数解释**：
    发生时间，毫秒
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_new_path
    string    **参数解释**：
    文件新路径
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_name
    string    **参数解释**：
    文件名称
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_sha256
    string    **参数解释**：
    文件sha256
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_action
    string    **参数解释**：
    文件动作
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_operation
    integer    **参数解释**：
    文件操作类型
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_size
    integer    **参数解释**：
    文件大小
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_hash
    string    **参数解释**：
    文件hash,当前为sha256
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_desc
    string    **参数解释**：
    文件描述
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].is_dir
    boolean    **参数解释**：
    是否目录
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_mtime
    integer    **参数解释**：
    文件最后一次修改时间(毫秒)
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_atime
    integer    **参数解释**：
    文件最后一次访问时间(毫秒)
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_ctime
    integer    **参数解释**：
    文件最后一次状态改变时间(毫秒)
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_alias
    string    **参数解释**：
    文件别名
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_md5
    string    **参数解释**：
    文件md5
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_type
    string    **参数解释**：
    文件类型
    **取值范围**：
    不涉及
  event_forensic_info.file_forensic_list.[N].file_key_word
    string    **参数解释**：
    文件关键字
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_name
    string    **参数解释**：
    进程名称
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_path
    string    **参数解释**：
    进程文件路径
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_pid
    integer    **参数解释**：
    进程id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_uid
    integer    **参数解释**：
    进程用户id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_gid
    integer    **参数解释**：
    进程组id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_egid
    integer    **参数解释**：
    进程有效组id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_euid
    integer    **参数解释**：
    进程有效用户id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_username
    string    **参数解释**：
    运行进程的用户名
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_cmdline
    string    **参数解释**：
    进程文件命令行
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_start_time
    integer    **参数解释**：
    进程启动时间
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].process_file_hash
    string    **参数解释**：
    进程文件hash
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].ancestor_process_pid
    integer    **参数解释**：
    祖父进程id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].ancestor_process_cmdline
    string    **参数解释**：
    祖父进程命令行
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].ancestor_process_path
    string    **参数解释**：
    祖父进程路径
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].session_id
    integer    **参数解释**：
    会话id
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].event_num
    integer    **参数解释**：
    威胁事件数
    **取值范围**：
    不涉及
  event_forensic_info.process_chain_forensic.[N].[N].type
    string    **参数解释**：
    节点类型
    **取值范围**：
    - 0：进程
    - 1：注册表
    - 2：文件
  event_forensic_info.network_forensic.local_address
    string    **参数解释**：
    本地ip地址
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.local_port
    integer    **参数解释**：
    本地端口
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.src_ip
    string    **参数解释**：
    源ip
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.remote_address
    string    **参数解释**：
    远端ip地址(攻击者ip)
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.remote_port
    integer    **参数解释**：
    远程端口
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.protocol
    string    **参数解释**：
    协议
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.app_protocol
    string    **参数解释**：
    应用层协议
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.flow_direction
    string    **参数解释**：
    流量方向
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.count
    integer    **参数解释**：
    连接次数
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.first_time
    integer    **参数解释**：
    首次连接时间(毫秒)
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.last_time
    integer    **参数解释**：
    最后一连接时间(毫秒)
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.request_method
    string    **参数解释**：
    请求方法
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.request_url
    string    **参数解释**：
    请求地址
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.query_string
    string    **参数解释**：
    查询字符串
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.request_params
    string    **参数解释**：
    请求参数
    **取值范围**：
    不涉及
  event_forensic_info.network_forensic.request_header
    string    **参数解释**：
    请求头信息
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.user_id
    integer    **参数解释**：
    用户uid
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.user_gid
    integer    **参数解释**：
    用户gid
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.user_name
    string    **参数解释**：
    用户名称
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.user_group_name
    string    **参数解释**：
    用户组名称
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.user_home_dir
    string    **参数解释**：
    用户home目录
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.login_ip
    string    **参数解释**：
    用户登录ip
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.service_type
    string    **参数解释**：
    登录的服务类型
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.service_port
    integer    **参数解释**：
    登录服务端口
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.login_mode
    integer    **参数解释**：
    登录方式
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.login_last_time
    integer    **参数解释**：
    用户最后一次登录时间
    **取值范围**：
    不涉及
  event_forensic_info.user_forensic.login_fail_count
    integer    **参数解释**：
    用户登录失败次数
    **取值范围**：
    不涉及
  event_forensic_info.registry_forensic.reg_key
    string    **参数解释**：
    注册表KEY
    **取值范围**：
    不涉及
  event_forensic_info.registry_forensic.reg_value
    string    **参数解释**：
    注册表VALUE
    **取值范围**：
    不涉及
  event_forensic_info.registry_forensic.reg_new_key
    string    **参数解释**：
    注册表新KEY
    **取值范围**：
    不涉及
  event_forensic_info.registry_forensic.reg_op_type
    string    **参数解释**：
    注册表KEY/VALUE操作类型
    **取值范围**：
    不涉及
  event_forensic_info.abnormal_login_forensic.ip
    string    **参数解释**：
    IP
    **取值范围**：
    不涉及
  event_forensic_info.abnormal_login_forensic.user
    string    **参数解释**：
    用户
    **取值范围**：
    不涉及
  event_forensic_info.abnormal_login_forensic.country
    string    **参数解释**：
    国家
    **取值范围**：
    不涉及
  event_forensic_info.abnormal_login_forensic.sub_division
    string    **参数解释**：
    省份
    **取值范围**：
    不涉及
  event_forensic_info.abnormal_login_forensic.city
    string    **参数解释**：
    城市
    **取值范围**：
    不涉及
  event_forensic_info.abnormal_login_forensic.city_id
    integer    **参数解释**：
    登录源（映射地名）
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.container_status
    string    **参数解释**：
    容器状态
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.pod_uid
    string    **参数解释**：
    pod uid
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.pod_name
    string    **参数解释**：
    pod name
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.namespace
    string    **参数解释**：
    命名空间
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.cluster_id
    string    **参数解释**：
    集群id
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.image_id
    string    **参数解释**：
    镜像ID
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.priviledged
    boolean    **参数解释**：
    容器特权开放
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.pid_mode
    string    **参数解释**：
    容器pid命名空间模式
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.ipc_mode
    string    **参数解释**：
    容器ipc命名空间模式
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.network_mode
    string    **参数解释**：
    容器网络命名空间模式
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.publish_allports
    boolean    **参数解释**：
    容器开放所有端口
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.capabilities
    string    **参数解释**：
    容器权限
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.security_opts
    string    **参数解释**：
    容器安全选项
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.ports
    string    **参数解释**：
    容器开放端口
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.mounts
    string    **参数解释**：
    容器挂载目录
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.sys_call
    string    **参数解释**：
    系统调用
    **取值范围**：
    不涉及
  event_forensic_info.container_forensic.container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  event_forensic_info.malware_forensic.malware_family
    string    **参数解释**：
    恶意软件家族
    **取值范围**：
    不涉及
  event_forensic_info.malware_forensic.malware_name
    string    **参数解释**：
    恶意软件名称
    **取值范围**：
    不涉及
  event_forensic_info.malware_forensic.malware_type
    string    **参数解释**：
    恶意软件类型
    **取值范围**：
    不涉及
  event_forensic_info.malware_forensic.confidence
    integer    **参数解释**：
    置信度
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.event
    integer    **参数解释**：
    事件
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.type
    integer    **参数解释**：
    类型
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.owner
    string    **参数解释**：
    用户
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.name
    string    **参数解释**：
    命令
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.run_interval
    string    **参数解释**：
    运行间隔
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.hash
    string    **参数解释**：
    hash
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.mtime
    string    **参数解释**：
    hash
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.description
    string    **参数解释**：
    自启动项信息
    **取值范围**：
    不涉及
  event_forensic_info.auto_launch_forensic.path
    string    **参数解释**：
    进程文件命令行
    **取值范围**：
    不涉及
  event_forensic_info.kernel_forensic_list.[N].read_addr
    integer    **参数解释**：
    地址
    **取值范围**：
    不涉及
  event_forensic_info.kernel_forensic_list.[N].syscall_num
    integer    **参数解释**：
    系统调用编号
    **取值范围**：
    不涉及
  event_forensic_info.kernel_forensic_list.[N].function
    string    **参数解释**：
    系统函数
    **取值范围**：
    不涉及
  event_forensic_info.kernel_forensic_list.[N].module
    string    **参数解释**：
    内核模块
    **取值范围**：
    不涉及
  event_forensic_info.kernel_forensic_list.[N].ext_info
    string    **参数解释**：
    扩展信息
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.src_country
    string    **参数解释**：
    源国家
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.src_city
    string    **参数解释**：
    源城市
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.src_latitude
    integer    **参数解释**：
    源纬度
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.src_longitude
    integer    **参数解释**：
    源经度
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.dest_country
    string    **参数解释**：
    目的国家
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.dest_city
    string    **参数解释**：
    目的城市
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.dest_latitude
    integer    **参数解释**：
    目的纬度
    **取值范围**：
    不涉及
  event_forensic_info.geo_forensic.dest_longitude
    integer    **参数解释**：
    目的经度
    **取值范围**：
    不涉及
  event_forensic_info.stack_forensic.attack_input_value
    string    **参数解释**：
    攻击载荷
    **取值范围**：
    不涉及
  event_forensic_info.stack_forensic.app_stack
    string    **参数解释**：
    堆栈信息
    **取值范围**：
    不涉及
  event_forensic_info.stack_forensic.chk_probe
    integer    **参数解释**：
    攻击探针
    **取值范围**：
    不涉及
  event_forensic_info.stack_forensic.chk_rule
    integer    **参数解释**：
    特性规则
    **取值范围**：
    不涉及
  event_forensic_info.stack_forensic.plugin_name
    integer    **参数解释**：
    检测规则
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.type
    string    **参数解释**：
    阻断类型
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.msg
    string    **参数解释**：
    阻断原因
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.path
    string    **参数解释**：
    路径
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.image
    string    **参数解释**：
    镜像名称
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.version
    boolean    **参数解释**：
    镜像版本
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.result
    string    **参数解释**：
    阻断结果
    **取值范围**：
    不涉及
  event_forensic_info.image_block_forensic.time
    string    **参数解释**：
    发生时间
    **取值范围**：
    不涉及
  event_forensic_info.honey_forensic.[N].attack_ip
    string    **参数解释**：
    攻击源 IP
    **取值范围**：
    不涉及
  event_forensic_info.honey_forensic.[N].sandbox_name
    string    **参数解释**：
    隔离沙箱名称
    **取值范围**：
    不涉及
  event_forensic_info.honey_forensic.[N].service_name
    string    **参数解释**：
    欺骗服务
    **取值范围**：
    不涉及
  event_forensic_info.honey_forensic.[N].attack_type
    string    **参数解释**：
    攻击类型
    **取值范围**：
    - probe：探测
    - invade：入侵
  event_forensic_info.honey_forensic.[N].attack_method_desc
    string    **参数解释**：
    攻击手法
    **取值范围**：
    不涉及
  event_forensic_info.honey_forensic.[N].attack_desc
    string    **参数解释**：
    攻击行为
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event_class_id": "av_1008",
  "event_forensic_info": {
    "network_forensic": {
      "count": 1,
      "first_time": 1615564800000,
      "last_time": 1615564800000,
      "local_address": "1.1.1.1",
      "local_port": 0,
      "remote_address": "1.1.1.3",
      "remote_port": 0,
      "src_ip": "1.1.1.2"
    },
    "occur_time": 1615564800000
  },
  "event_type": 1001,
  "malware_file_hash": "d36b44b1cd6d5767f788ba326",
  "support_download_file": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
