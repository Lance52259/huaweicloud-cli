# ListAntiVirusTask

查看病毒扫描任务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
    必填
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    0
  --whether_paid_task
    required    boolean    query    **参数解释**:
    此次扫描任务是否付费
    **约束限制**:
    必选参数，仅支持指定布尔值
    **取值范围**:
    true（付费任务）、false（免费任务）
    **默认取值**:
    不涉及
  --begin_time
    optional    string    query    **参数解释**：
    自定义筛选任务的开始时间（任务启动时间≥该时间）
    **约束限制**：
    与last_days互斥，需与end_time同时传参，格式需合法
    **取值范围**：
    UTC时区，格式为YYYY-MM-DD HH:MM:SS
    **默认取值**：
    不涉及
  --end_time
    optional    string    query    **参数解释**：
    自定义筛选任务的结束时间（任务启动时间≤该时间）
    **约束限制**：
    与last_days互斥，需与begin_time同时传参，且需大于等于begin_time
    **取值范围**：
    UTC时区，格式为YYYY-MM-DD HH:MM:SS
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
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_task_status
    optional    array<string>    query    服务器扫描状态，
    **参数解释**：
    服务器扫描状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下4种
      - scanning ：扫描中
      - success ：扫描成功
      - fail ：扫描失败
      - cancel ：取消扫描
    **默认取值**:
    不涉及
  --last_days
    optional    integer    query    **参数解释**:
    查询时间范围天数
    **约束限制**:
    与begin_time、end_time互斥，不可同时传参，优先按last_days筛选
    **取值范围**:
    最小值1，最大值90（支持查询近90天内任务）
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --task_name
    optional    string    query    **参数解释**:
    任务名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --task_status
    optional    string    query    **参数解释**:
    任务状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下4种
      - scanning：扫描中
      - cancel：已取消
      - fail：扫描失败
      - finish：已完成
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAntiVirusTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAntiVirusTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "host_task_status": [
      "value1"
    ],
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "task_name": "value",
    "task_status": "value",
    "whether_paid_task": true
  }
}
```

```bash
hcloud HSS ListAntiVirusTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].task_id
    string    **参数解释**：
    任务ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].task_name
    string    **参数解释**:
    任务名称
    **取值范围**:
    最大长度255个unicode字符。
  data_list.[N].scan_type
    string    **参数解释**：
    任务类型
    **取值范围**：
    包含如下:
      - quick ：快速扫描
      - full : 全盘扫描
      - custom : 自定义扫描
  data_list.[N].start_type
    string    **参数解释**：
    启动类型
    **取值范围**：
    包含如下
      - now：立即启动
      - later：稍后启动
      - period：周期启动
  data_list.[N].action
    string    **参数解释**:
    处置动作
    **取值范围**:
    - auto：自动处置
    - manual：人工处置
  data_list.[N].start_time
    integer    **参数解释**：
    启动时间
    **取值范围**：
    最小值0，最大值9223372036854775807；时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算）；单位：ms
  data_list.[N].task_status
    string    **参数解释**:
    任务状态
    **取值范围**:
    包含如下2种
      - scanning：扫描中
      - finish：扫描完成
  data_list.[N].host_num
    integer    **参数解释**:
    关联服务器数
    **取值范围**:
    非负整数，最小值0；单位：台
  data_list.[N].success_host_num
    integer    **参数解释**:
    扫描成功服务器数
    **取值范围**:
    非负整数，最小值0；单位：台
  data_list.[N].fail_host_num
    integer    **参数解释**:
    扫描失败服务器数
    **取值范围**:
    非负整数，最小值0；单位：台
  data_list.[N].cancel_host_num
    integer    **参数解释**:
    已取消服务器数
    **取值范围**:
    非负整数，最小值0；单位：台
  data_list.[N].host_info_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_info_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_info_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].host_info_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].host_info_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].host_info_list.[N].start_time
    integer    **参数解释**：
    启动时间
    **取值范围**：
    最小值0，最大值9223372036854775807；时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算）；单位：ms
  data_list.[N].host_info_list.[N].run_duration
    integer    **参数解释**:
    运行时长
    **取值范围**:
    非负整数，最小值0；单位：s（秒）
  data_list.[N].host_info_list.[N].scan_progress
    string    **参数解释**：
    扫描进度
    **取值范围**：
    字符串格式，支持百分比（如“50%”）或0-100的数值字符串
  data_list.[N].host_info_list.[N].virus_num
    integer    **参数解释**
    新发现病毒数量
    **取值范围**
    非负整数，最小值0；单位：个
  data_list.[N].host_info_list.[N].scan_file_num
    integer    **参数解释**:
    已扫描的文件数量
    **取值范围**:
    非负整数，最小值0；单位：个
  data_list.[N].host_info_list.[N].host_task_status
    string    **参数解释**:
    服务器扫描状态
    **取值范围**:
    - scanning ：扫描中
    - success ：扫描成功
    - fail ：扫描失败
    - cancel ：取消扫描
  data_list.[N].host_info_list.[N].fail_reason
    string    **参数解释**:
    失败原因
    **取值范围**:
    字符长度0-512位
  data_list.[N].host_info_list.[N].deleted
    boolean    **参数解释**：
    是否删除
    **取值范围**：
    包含如下:
      - true ：已删除
      - false : 未删除
  data_list.[N].host_info_list.[N].whether_using_quota
    integer    **参数解释**：
    是否使用病毒查杀按次计费配额
    **取值范围**：
    0（未使用）、1（已使用）
  data_list.[N].host_info_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  data_list.[N].host_info_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].host_info_list.[N].host_status
    string    **参数解释**：
    主机状态
    **取值范围**:
    - ACTIVE：正在运行
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  data_list.[N].host_info_list.[N].agent_status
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
  data_list.[N].host_info_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
     - closed ：关闭
     - opened ：开启
  data_list.[N].host_info_list.[N].os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_info_list.[N].os_version
    string    **参数解释**：
    系统版本号
    **取值范围**：
    字符长度0-64位
  data_list.[N].rescan
    boolean    是否需要重新扫描
  data_list.[N].whether_paid_task
    boolean    此次扫描任务是否付费
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "action": "manual",
      "cancel_host_num": 0,
      "fail_host_num": 0,
      "host_info_list": [
        {
          "agent_id": "5dd59023ad***02f9f43743dff3b8172**271ad36e5aedecf327119",
          "agent_status": "online",
          "asset_value": "common",
          "deleted": false,
          "host_id": "eedf8817-f486-4c4f-a395-b8373ecc7ef4",
          "host_name": "agentcompile-2",
          "host_status": "ACTIVE",
          "host_task_status": "scanning",
          "os_name": "EulerOS",
          "os_type": "Linux",
          "os_version": "2.5",
          "private_ip": "172.16.0.**",
          "protect_status": "opened",
          "public_ip": "100.85.219.**",
          "run_duration": 0,
          "scan_file_num": 0,
          "scan_progress": "0%",
          "start_time": 1737532317458,
          "virus_num": 4,
          "whether_using_quota": 0
        }
      ],
      "host_num": 1,
      "rescan": false,
      "scan_type": "quick",
      "start_time": 1737532317458,
      "start_type": "now",
      "success_host_num": 0,
      "task_id": "291***af8-7ba2-4a39-9522-d1***2033db",
      "task_name": "快速查杀-20250122155127",
      "task_status": "scanning",
      "whether_paid_task": false
    }
  ],
  "total_num": 126
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
