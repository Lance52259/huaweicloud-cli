# BatchStartWebTamperProtection

批量开启网页防篡改防护。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/webtamper/protection/batch-open`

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
  --host_id_list.[N]
    required    array<string>    body    **参数解释**:
    需要开启防护的服务器ID，仅支持填写未开启网页防篡改防护的服务器ID。
    **约束限制** :
    仅支持填写未开启网页防篡改防护的服务器ID。
    **取值范围**:
    字符长度0-128位。
    **默认取值** :
    不涉及
  --protect_dir_info.protect_dir_list.[N].protect_dir
    required    string    body    **参数解释**:
    防护目录
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位。Linux服务器，必须以/开头，不能以/结尾，只能包含英文大小写字母，数字，下划线，中划线和点。Windows服务器，目录名不能包含;/*?"<>|，不能以空格开头，不能以\结尾。
    **默认取值**:
    不涉及
  --charging_mode
    optional    string    body    **参数解释**:
    计费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle: 包年/包月，可填写resource_id。
    - on_demand: 按需计费，无需填写resource_id。
    
    **默认取值**:
    on_demand
  --enable_privileged_process
    optional    boolean    body    **参数解释**:
    特权进程开启状态
    **约束限制**:
    不涉及
    **取值范围**:
    - True ：开启特权进程，必须填写privileged_process_info。
    - False ：关闭特权进程，无需填写privileged_process_info。
    
    **默认取值**:
    False
  --enable_rasp_protect
    optional    boolean    body    **参数解释**:
    动态网页防篡改开启状态，仅Linux服务器支持。
    **约束限制**:
    仅Linux服务器支持开启动态网页防篡改，Windows服务器不可填写该字段。
    **取值范围**:
    - True ：开启动态网页防篡改，必须填写rasp_path。
    - False ：关闭动态网页防篡改，无需填写rasp_path。
    
    **默认取值**:
    False
  --enable_timing_off
    optional    boolean    body    **参数解释**:
    定时开关设置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - True ：开启定时关闭防护功能，必须填写timing_off_config_info。
    - False ：关闭定时关闭防护功能，无需填写timing_off_config_info。
    
    **默认取值**:
    False
  --privileged_process_info.privileged_child_status
    optional    boolean    body    **参数解释**:
    特权进程子进程可信状态
    **约束限制** :
    不涉及
    **取值范围**:
    - True ：开启特权进程子进程可信。
    - False ：关闭特权进程子进程可信。
    
    **默认取值** :
    False
  --privileged_process_info.privileged_process_path_list.[N]
    optional    array<string>    body    **参数解释**:
    特权进程文件路径
    **约束限制** :
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值** :
    不涉及
  --protect_dir_info.exclude_file_type
    optional    string    body    **参数解释**:
    排除文件类型
    **约束限制**:
    不涉及
    **取值范围**:
    文件类型只能输入字母、数字，最多支持10个文件类型，每个文件类型长度不超过10个字符，多个文件类型以分号隔开。
    **默认取值**:
    不涉及
  --protect_dir_info.protect_dir_list.[N].exclude_child_dir
    optional    string    body    **参数解释**:
    排除子目录
    **约束限制**:
    不涉及
    **取值范围**:
    子目录名必须是防护目录的有效相对路径，目录名最大长度不能超过256个字符，最多可添加10个子目录，多个子目录用;隔开。Linux服务器的子目录名不能以/开头或结尾，Windows服务器的子目录名不能以\开头或结尾。
    **默认取值**:
    不涉及
  --protect_dir_info.protect_dir_list.[N].exclude_file_path
    optional    string    body    **参数解释**:
    排除文件路径
    **约束限制**:
    仅Linux服务器支持填写排除文件路径，Windows服务器不可填写该字段。
    **取值范围**:
    排除文件路径必须是防护目录的有效相对路径，不能以/开头或结尾，文件路径最大长度不能超过256个字符；最多可添加50个文件路径，多个文件路径用;隔开。
    **默认取值**:
    不涉及
  --protect_dir_info.protect_dir_list.[N].local_backup_dir
    optional    string    body    **参数解释**:
    本地备份路径，Linux服务器必须填写该字段。
    **约束限制**:
    仅Linux服务器需要填写本地备份路径，Windows服务器不可填写该字段。
    **取值范围**:
    本地备份路径不能包含;字符，不能以空格开头，不能以/结尾，本地备份路径长度不得超过256个字符。
    **默认取值**:
    不涉及
  --protect_dir_info.protect_mode
    optional    string    body    **参数解释**:
    防护模式，仅Linux服务器支持设置防护模式为告警模式，Windows服务器仅支持拦截模式。
    **约束限制**:
    不涉及
    **取值范围**:
    - recovery ：拦截模式。
    - alarm ：告警模式，仅Linux服务器支持。
    
    **默认取值**:
    recovery
  --rasp_path
    optional    string    body    **参数解释**:
    动态网页防篡改的Tomcat bin目录，仅Linux服务器支持。
    **约束限制**:
    仅Linux服务器支持配置动态网页防篡改的Tomcat bin目录，Windows服务器不可填写该字段。
    **取值范围**:
    字符长度1-256位，必须以/开头，不能以/结尾，只能包含英文大小写字母，数字，下划线，中划线和点。
    **默认取值**:
    不涉及
  --resource_id
    optional    string    body    **参数解释**:
    资源ID，即网页防篡改配额的配额ID，当charging_mode选择packet_cycle时可填写该字段，表示使用一个指定配额，也可不填写该字段，表示随机选择符合的配额。
    **约束限制** :
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值** :
    不涉及
  --tags.[N].key
    optional    string    body    **参数解释**：
    键
    **取值范围**:
    最大长度128个unicode字符。 key不能为空
  --tags.[N].value
    optional    string    body    **参数解释**：
    值
    **取值范围**:
    最大长度255个unicode字符。
  --timing_off_config_info.timing_range_list.[N].description
    optional    string    body    **参数解释**:
    自动关闭防护的时间段描述
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-20位
    **默认取值**:
    不涉及
  --timing_off_config_info.timing_range_list.[N].time_range
    optional    string    body    **参数解释**:
    自动关闭防护的时间段范围，开始时间与结束之间用中划线相连，如15:00-15:30。
    **约束限制**:
    每个时间段最短不能少于5分钟。多个时间段之间不允许重叠，且两段时间间隔必须大于5分钟（时间00:00和23:59特例除外）。
    **取值范围**:
    字符长度0-20位
    **默认取值**:
    不涉及
  --timing_off_config_info.week_off_list.[N]
    optional    array<integer>    body    **参数解释**:
    自动关闭防护周期
    **约束限制**:
    不涉及
    **取值范围**:
    - 1 ：周一。
    - 2 ：周二。
    - 3 ：周三。
    - 4 ：周四。
    - 5 ：周五。
    - 6 ：周六。
    - 7 ：周日。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchStartWebTamperProtection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchStartWebTamperProtection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charging_mode": "packet_cycle",
    "enable_privileged_process": false,
    "enable_rasp_protect": false,
    "enable_timing_off": false,
    "host_id_list": [
      {}
    ],
    "privileged_process_info": {
      "privileged_child_status": false,
      "privileged_process_path_list": [
        {}
      ]
    },
    "protect_dir_info": {
      "exclude_file_type": "log;pid;text",
      "protect_dir_list": [
        {
          "exclude_child_dir": "test",
          "exclude_file_path": "test.log",
          "local_backup_dir": "/root/test2",
          "protect_dir": "/root/test"
        }
      ],
      "protect_mode": "recovery"
    },
    "rasp_path": "/usr/local/tomcat/bin",
    "resource_id": "a8b8c960-0057-4c32-9ece-567a3641ff25",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "timing_off_config_info": {
      "timing_range_list": [
        {
          "description": "close",
          "time_range": "15:00-15:30"
        }
      ],
      "week_off_list": [
        {}
      ]
    }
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
hcloud HSS BatchStartWebTamperProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
