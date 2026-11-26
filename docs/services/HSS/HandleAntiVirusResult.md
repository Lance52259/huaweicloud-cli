# HandleAntiVirusResult

处置病毒扫描结果。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/antivirus/result/operate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --operate_type
    required    string    body    处理方式，包含如下:
      - mark_as_handled：手动处理
      - ignore：忽略
      - add_to_alarm_whitelist：加入告警白名单
      - manual_isolate_and_kill：隔离文件
      - unhandle：取消手动处理
      - do_not_ignore：取消忽略
      - remove_from_alarm_whitelist：删除告警白名单
      - do_not_isolate_or_kill：取消隔离文件
  --event_white_rules.[N].agent_ids.[N]
    optional    array<string>    body    agentID
  --event_white_rules.[N].event_type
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
  --event_white_rules.[N].field_key
    optional    string    body    加白字段，包含如下:
    - file_path ：文件路径
  --event_white_rules.[N].field_value
    optional    string    body    加白字段值
  --event_white_rules.[N].instance_ids.[N]
    optional    array<string>    body    实例ID
  --event_white_rules.[N].judge_type
    optional    string    body    通配符，包含如下:
    - equal ：相等
    - contain ：包含
  --event_white_rules.[N].scope
    optional    boolean    body    **参数解释**:
    是否选择所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
    **默认取值**:
    false
  --memo
    optional    string    body    **参数解释**
    备注信息
    **取值范围**
    字符长度0-512位
  --operate_results.[N].agent_id
    optional    string    body    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --operate_results.[N].event_type
    optional    integer    body    **参数解释**:
    病毒查杀结果对应的事件类型标识
    **取值范围**:
    0-10（具体含义：0=文件病毒事件、1=内存病毒事件...，详见产品错误码/枚举文档）
  --operate_results.[N].file_attr
    optional    string    body    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  --operate_results.[N].file_hash
    optional    string    body    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  --operate_results.[N].file_path
    optional    string    body    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  --operate_results.[N].occur_time
    optional    integer    body    **参数解释**：
    发生时间，毫秒
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  --operate_results.[N].result_id
    optional    string    body    病毒查杀结果ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS HandleAntiVirusResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS HandleAntiVirusResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_white_rules": [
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
    "memo": "memo",
    "operate_results": [
      {
        "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
        "event_type": 1001,
        "file_attr": "33261",
        "file_hash": "4845dbb7c2e3e064d88d844cd23883703b02c31dbc7be8cfee84e291eca5cb7e",
        "file_path": "/root",
        "occur_time": 1615564800000,
        "result_id": "0009bae0-8700-11eb-bb3f-fa163e01e338"
      }
    ],
    "operate_type": "ignore"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS HandleAntiVirusResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
