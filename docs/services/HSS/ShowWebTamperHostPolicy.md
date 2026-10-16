# ShowWebTamperHostPolicy

查看网页防篡改策略信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/{{host_id}}/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID，要求服务器已开启网页防篡改防护，或已关闭防护但未删除网页防篡改策略
    **约束限制**:
    需要使用 ListWtpProtectHost 接口查询网页防篡改主机防护状态列表信息，在 ListWtpProtectHost 接口的响应体中存在的host_id是符合查询条件的服务器ID
    **取值范围**:
    字符长度1-256位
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
```

## 请求示例

```bash
hcloud HSS ShowWebTamperHostPolicy --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protect_dir_num
    integer    **参数解释**:
    防护目录数
    **取值范围**:
    最小值0，最大值50
  protect_dir_info.protect_dir_list.[N].protect_dir
    string    **参数解释**:
    防护目录
    **取值范围**:
    字符长度0-512位
  protect_dir_info.protect_dir_list.[N].exclude_child_dir
    string    **参数解释**:
    排除子目录
    **取值范围**:
    字符长度0-512位
  protect_dir_info.protect_dir_list.[N].exclude_file_path
    string    **参数解释**:
    排除文件路径
    **取值范围**:
    字符长度0-512位
  protect_dir_info.protect_dir_list.[N].exclue_file_path
    string    **参数解释**:
    排除文件路径--字段已废弃，请使用exclude_file_path。
    **取值范围**:
    字符长度0-512位
  protect_dir_info.protect_dir_list.[N].local_backup_dir
    string    **参数解释**:
    本地备份路径，仅Linux服务器支持设置本地备份路径。
    **取值范围**:
    字符长度0-512位
  protect_dir_info.protect_dir_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    - closed ：未开启。
    - opened ：防护中。
    - opening ：开启中。
    - closing ：关闭中。
    - open_failed ：防护失败。
  protect_dir_info.protect_dir_list.[N].error
    string    **参数解释**:
    失败原因，当防护状态为open_failed时存在失败原因
    **取值范围**:
    字符长度0-512位
  protect_dir_info.exclude_file_type
    string    **参数解释**:
    排除文件类型
    **取值范围**:
    字符长度0-512位
  protect_dir_info.protect_mode
    string    **参数解释**:
    防护模式。
    **取值范围**:
    - recovery ：拦截模式。
    - alarm ：告警模式，仅Linux服务器支持告警模式。
  enable_timing_off
    boolean    **参数解释**:
    定时开关状态
    **取值范围**:
    - True ：开启定时关闭防护功能。
    - False ：未开启定时关闭防护功能。
  timing_off_config_info.week_off_list.[N]
    array<integer>    **参数解释**:
    自动关闭防护周期
    **取值范围**:
    - 1 ：周一。
    - 2 ：周二。
    - 3 ：周三。
    - 4 ：周四。
    - 5 ：周五。
    - 6 ：周六。
    - 7 ：周日。
  timing_off_config_info.timing_range_list.[N].time_range
    string    **参数解释**:
    自动关闭防护的时间段范围
    **取值范围**:
    字符长度0-512位
  timing_off_config_info.timing_range_list.[N].description
    string    **参数解释**:
    自动关闭防护的时间段描述
    **取值范围**:
    字符长度0-512位
  enable_rasp_protect
    boolean    **参数解释**:
    动态网页防篡改开启状态，仅Linux服务器支持设置动态网页防篡改。
    **取值范围**:
    - True ：开启动态网页防篡改防护。
    - False ：未开启动态网页防篡改防护。
  rasp_path
    string    **参数解释**:
    动态网页防篡改的Tomcat bin目录。
    **取值范围**:
    字符长度0-512位
  enable_privileged_process
    boolean    **参数解释**:
    特权进程开启状态
    **取值范围**:
    - True ：开启特权进程。
    - False ：未开启特权进程。
  privileged_child_status
    boolean    **参数解释**:
    特权进程子进程可信状态，需先开启特权进程
    **取值范围**:
    - True ：开启特权进程子进程可信。
    - False ：未开启特权进程子进程可信。
  privileged_process_path_list.[N]
    array<string>    **参数解释**:
    特权进程文件路径
    **取值范围**:
    字符长度0-512位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_privileged_process": true,
  "enable_rasp_protect": true,
  "enable_timing_off": true,
  "privileged_child_status": true,
  "privileged_process_path_list": [
    "/usr/bin/echo"
  ],
  "protect_dir_info": {
    "exclude_file_type": "log;pid;text",
    "protect_dir_list": [
      {
        "error": "The protected directory or backup directory was not found.",
        "local_backup_dir": "/root/test2",
        "protect_dir": "/root/test1",
        "protect_status": "open_failed"
      },
      {
        "error": "The protected directory or backup directory was not found.",
        "exclude_child_dir": "pro",
        "exclude_file_path": "path",
        "local_backup_dir": "/root/test4",
        "protect_dir": "/root/test3",
        "protect_status": "open_failed"
      }
    ],
    "protect_mode": "recovery"
  },
  "protect_dir_num": 1,
  "rasp_path": "/usr/bin/tomcat/bin",
  "timing_off_config_info": {
    "timing_range_list": [
      {
        "description": "close",
        "time_range": "02:00-04:00"
      },
      {
        "time_range": "12:05-14:00"
      }
    ],
    "week_off_list": [
      1,
      2,
      4,
      6
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
