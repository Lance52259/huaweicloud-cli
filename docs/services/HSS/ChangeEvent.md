# ChangeEvent

处理告警事件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/event/operate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --container_id
    optional    string    query    容器Id
  --container_name
    optional    string    query    容器实例名称
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --operate_event_list.[N].event_class_id
    required    string    body    **参数解释**：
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
  --operate_event_list.[N].event_id
    required    string    body    **参数解释**：
    事件ID
    **取值范围**：
    字符长度1-64位
  --operate_event_list.[N].event_type
    required    integer    body    **参数解释**：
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
  --operate_event_list.[N].occur_time
    required    integer    body    **参数解释**：
    发生时间，毫秒
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  --operate_type
    required    string    body    **参数解释**：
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
  --event_white_rule_list.[N].agent_ids.[N]
    optional    array<string>    body    agentID
  --event_white_rule_list.[N].event_type
    optional    integer    body    **参数解释**：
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
  --event_white_rule_list.[N].field_key
    optional    string    body    **参数解释**：
    加白字段
    **取值范围**:
    - file/process hash：进程/文件hash。
    - file_path：文件路径。
    - process_path：进程路径。
    - login_ip：登录ip。
    - reg_key：注册表key。
    - process_cmdline：进程命令行。
    - username：用户名。
  --event_white_rule_list.[N].field_value
    optional    string    body    加白字段值
  --event_white_rule_list.[N].instance_ids.[N]
    optional    array<string>    body    实例ID
  --event_white_rule_list.[N].judge_type
    optional    string    body    **参数解释**：
    通配符
    **取值范围**:
    - equal：相等。
    - contain：包含。
  --event_white_rule_list.[N].scope
    optional    boolean    body    **参数解释**:
    是否选择所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
    **默认取值**:
    false
  --handler
    optional    string    body    **参数解释**：
    备注信息，已处理的告警才有
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].agent_id
    optional    string    body    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --operate_event_list.[N].operate_detail_list.[N].container_id
    optional    string    body    容器ID
  --operate_event_list.[N].operate_detail_list.[N].container_name
    optional    string    body    容器名称
  --operate_event_list.[N].operate_detail_list.[N].file_attr
    optional    string    body    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].file_hash
    optional    string    body    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].file_path
    optional    string    body    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].hash
    optional    string    body    **参数解释**：
    告警事件hash，仅用于告警白名单
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].keyword
    optional    string    body    **参数解释**：
    告警事件关键字，仅用于告警白名单
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].login_ip
    optional    string    body    **参数解释**：
    登录源IP
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].login_user_name
    optional    string    body    **参数解释**：
    登录用户名
    **取值范围**：
    字符长度1-256位
  --operate_event_list.[N].operate_detail_list.[N].private_ip
    optional    string    body    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  --operate_event_list.[N].operate_detail_list.[N].process_pid
    optional    integer    body    **参数解释**：
    进程ID
    **取值范围**：
    最小值0，最大值2147483647
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ChangeEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_white_rule_list": [
      {
        "agent_ids": [
          {}
        ],
        "event_type": 1001,
        "field_key": "string",
        "field_value": "string",
        "instance_ids": [
          {}
        ],
        "judge_type": "string",
        "scope": true
      }
    ],
    "handler": "handler",
    "operate_event_list": [
      {
        "event_class_id": "malware_1001",
        "event_id": "0009bae0-8700-11eb-bb3f-fa163e01e338",
        "event_type": 1001,
        "occur_time": 1615564800000,
        "operate_detail_list": [
          {
            "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
            "container_id": "string",
            "container_name": "string",
            "file_attr": "33261",
            "file_hash": "4845dbb7c2e3e064d88d844cd23883703b02c31dbc7be8cfee84e291eca5cb7e",
            "file_path": "/root",
            "hash": "7e2368dcab39184f55203a3d6a901016633f7a43e5d36d0e116083d9a37c3557",
            "keyword": "/root/test",
            "login_ip": "127.0.0.1",
            "login_user_name": "root",
            "private_ip": "string",
            "process_pid": 313
          }
        ]
      }
    ],
    "operate_type": "ignore"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "container_name": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ChangeEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
