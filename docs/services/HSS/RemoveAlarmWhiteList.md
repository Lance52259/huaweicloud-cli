# RemoveAlarmWhiteList

删除告警白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`DELETE /v5/{{project_id}}/event/white-list/alarm`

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
  --data_list.[N].delete_white_rule
    optional    boolean    body    **参数解释**:
    是否删除告警白名单规则(仅删除的白名单是规则类型时使用)
    **约束限制**:
    不涉及
    **取值范围**:
    - true：删除告警白名单规则
    - false: 不删除告警白名单规则
    
    **默认取值**:
    不涉及
  --data_list.[N].description
    optional    string    body    **参数解释**:
    描述信息。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --data_list.[N].event_type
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
  --data_list.[N].field_value
    optional    string    body    **参数解释**:
    加白字段值
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --data_list.[N].file_hash
    optional    string    body    **参数解释**:
    文件哈希
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --data_list.[N].file_path
    optional    string    body    **参数解释**:
    文件路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --data_list.[N].hash
    optional    string    body    **参数解释**:
    事件白名单SHA256
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --data_list.[N].judge_type
    optional    string    body    **参数解释**:
    通配符
    **约束限制**:
    不涉及
    **取值范围**:
      - "equal"： 相等
      - "not_equal"：不相等
      - "contain"： 包含
      - "not_contain"： 不包含
    
    **默认取值**:
    不涉及
  --data_list.[N].white_field
    optional    string    body    **参数解释**:
    加白字段
    **约束限制**:
    不涉及
    **取值范围**:
    - "file_path"：文件路径
    - "process_path"：进程路径
    - "login_ip"：登录ip
    - "reg_key"：注册表key
    - "process_cmdline"： 进程命令行
    - "username"： 用户名
    
    **默认取值**:
    不涉及
  --delete_all
    optional    boolean    body    **参数解释**:
    是否删除所有白名单内容
    1、删除所有白名单时，必须填。删除所有某种类型白名单时，请同时填写event_type参数
    2、删除具体某些白名单时，请填写data_list。
    **约束限制**:
    不涉及
    **取值范围**:
    - true ：删除所有白名单内容
    - false ：不删除所有白名单内容
    
    **默认取值**:
    false
  --event_type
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
  --restore_alarm
    optional    boolean    body    **参数解释**:
    是否需要恢复相关告警
    **约束限制**:
    不涉及
    **取值范围**:
    - true ：恢复告警
    - false ：不恢复告警
    
    **默认取值**:
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS RemoveAlarmWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS RemoveAlarmWhiteList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_list": [
      {
        "delete_white_rule": true,
        "description": "description",
        "event_type": 1001,
        "field_value": "string",
        "file_hash": "string",
        "file_path": "string",
        "hash": "81b6d5aeb96da420338fa42552db3c4f114673672de66fed6ff8d38de9cc866f",
        "judge_type": "string",
        "white_field": "string"
      }
    ],
    "delete_all": false,
    "event_type": 1001,
    "restore_alarm": false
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
hcloud HSS RemoveAlarmWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
