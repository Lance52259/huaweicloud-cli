# ListAlerts

搜索告警列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/alerts/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --from_date
    optional    string    body    搜索开始时间，例如：2023-02-20T00:00:00.000Z
  --limit
    optional    integer    body    分页大小
  --offset
    optional    integer    body    偏移量
  --order
    optional    string    body    排序方式：DESC | ASC
  --sort_by
    optional    string    body    排序字段：create_time | update_time
  --to_date
    optional    string    body    搜索结束时间，例如：2023-02-27T23:59:59.999Z
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListAlerts/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListAlerts/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ListAlerts/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  total
    integer    告警总数
  size
    integer    分页大小
  page
    integer    分页的页码
  success
    boolean    是否成功
  data.[N].create_time
    string    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.version
    string    告警对象的版本，该字段的值必须为云SSA服务确定的官方发布版本之一
  data.[N].data_object.id
    string    事件唯一标识，UUID格式，最大36个字符
  data.[N].data_object.domain_id
    string    数据投递后，被委托用户的domain_id
  data.[N].data_object.region_id
    string    数据投递后，被委托用户的region_id
  data.[N].data_object.workspace_id
    string    当前的工作空间id
  data.[N].data_object.labels
    string    标签，仅展示
  data.[N].data_object.environment.vendor_type
    string    环境供应商
  data.[N].data_object.environment.domain_id
    string    租户id
  data.[N].data_object.environment.region_id
    string    区域id，全局服务global
  data.[N].data_object.environment.cross_workspace_id
    string    数据投递前的源工作空间id，在源空间下值为null，投递后为被委托用户的id
  data.[N].data_object.environment.project_id
    string    项目id， 全局服务默认null
  data.[N].data_object.data_source.source_type
    integer    数据源类型，取值范围如下：
    1 - 云上产品
    2 - 第三方产品
    3 - 租户私有产品
  data.[N].data_object.data_source.domain_id
    string    数据源产品所属账号的id
  data.[N].data_object.data_source.project_id
    string    数据源产品所属项目的id
  data.[N].data_object.data_source.region_id
    string    数据源产品所在区域，具体取值范围查看云地区和终端节点定义
  data.[N].data_object.data_source.company_name
    string    数据源产品所属公司的名称
  data.[N].data_object.data_source.product_name
    string    数据源产品的名称
  data.[N].data_object.data_source.product_feature
    string    产品功能特性名称，用来指明检测到当前事件的产品的功能特性
  data.[N].data_object.data_source.product_module
    string    检测模块列表
  data.[N].data_object.first_observed_time
    string    首次发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.last_observed_time
    string    最近发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.create_time
    string    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.arrive_time
    string    接收时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.title
    string    告警标题
  data.[N].data_object.description
    string    告警描述信息
  data.[N].data_object.source_url
    string    告警URL链接，指向数据源产品中有关当前事件说明的页面
  data.[N].data_object.count
    integer    事件发生次数
  data.[N].data_object.confidence
    integer    事件的置信度。置信度的定义旨在说明识别的行为或问题的可能性。
    取值范围：0-100，0表示置信度为0%，100表示置信度为100%
  data.[N].data_object.severity
    string    严重性等级，取值范围：Tips | Low | Medium | High | Fatal
    说明：
    0: Tips – 未发现任何问题。
    1: Low – 无需针对问题执行任何操作。
    2: Medium – 问题需要处理，但不紧急。
    3: High – 问题必须优先处理。
    4: Fatal – 问题必须立即处理，以防止产生进一步的损害
  data.[N].data_object.criticality
    integer    关键性，是指事件涉及的资产的重要性级别。
    取值范围：0-100，0表示资产不关键，100表示最关键资产
  data.[N].data_object.alert_type.category
    string    类别
  data.[N].data_object.alert_type.alert_type
    string    告警类型
  data.[N].data_object.network_list.[N].direction
    string    方向，取值范围：IN | OUT
  data.[N].data_object.network_list.[N].protocol
    string    协议，包含7层和4层的协议
    参考：IANA registered name
    https://www.iana.org/assignments/protocol-numbers/protocol-numbers.xhtml
  data.[N].data_object.network_list.[N].src_ip
    string    源IP地址
  data.[N].data_object.network_list.[N].src_port
    integer    源端口，0–65535
  data.[N].data_object.network_list.[N].src_domain
    string    源域名
  data.[N].data_object.network_list.[N].src_geo.latitude
    number    纬度
  data.[N].data_object.network_list.[N].src_geo.longitude
    number    经度
  data.[N].data_object.network_list.[N].src_geo.city_code
    string    城市编码
  data.[N].data_object.network_list.[N].src_geo.country_code
    string    国家编码，参考ISO 3166-1 alpha-2，例如：CN | US | DE | IT | SG
  data.[N].data_object.network_list.[N].dest_ip
    string    目的IP地址
  data.[N].data_object.network_list.[N].dest_port
    string    目的端口，0–65535
  data.[N].data_object.network_list.[N].dest_domain
    string    目的域名
  data.[N].data_object.network_list.[N].dest_geo.latitude
    number    纬度
  data.[N].data_object.network_list.[N].dest_geo.longitude
    number    经度
  data.[N].data_object.network_list.[N].dest_geo.city_code
    string    城市编码
  data.[N].data_object.network_list.[N].dest_geo.country_code
    string    国家编码，参考ISO 3166-1 alpha-2，例如：CN | US | DE | IT | SG
  data.[N].data_object.resource_list.[N].id
    string    云服务资产id
  data.[N].data_object.resource_list.[N].name
    string    资产名称
  data.[N].data_object.resource_list.[N].type
    string    资产类型(cloudservers;servers;vm;pm;instances;publicips;ip;website;vpcs;securityGroups;device)
  data.[N].data_object.resource_list.[N].provider
    string    云服务名称；引用云RMS provider字段
  data.[N].data_object.resource_list.[N].region_id
    string    区域；按照云regionId填写
  data.[N].data_object.resource_list.[N].domain_id
    string    资产所属账号ID，UUID格式
  data.[N].data_object.resource_list.[N].project_id
    string    资产所属项目ID，UUID格式
  data.[N].data_object.resource_list.[N].ep_id
    string    企业项目id
  data.[N].data_object.resource_list.[N].ep_name
    string    企业项目名称
  data.[N].data_object.resource_list.[N].tags
    object    资产标签
    1、最多50个key/values对
    2、values：最大255字符，取值范围：字母数字,空格,+, -, =, ., _, :, /,@
  data.[N].data_object.remediation.recommendation
    string    推荐处理方法
  data.[N].data_object.remediation.url
    string    链接，指向该事件的一般修复信息。该URL必须可以从公网访问，不需要提供凭证
  data.[N].data_object.verification_state
    string    验证状态，标识事件的准确性。可选类型如下：
    Unknown – 未知
    True_Positive – 确认
    False_Positive – 误报
    默认填写Unknown
  data.[N].data_object.handle_status
    string    事件处理状态，可选类型如下：
    Open – 打开，默认
    Block – 阻塞
    Closed – 关闭
    默认填写Open
  data.[N].data_object.sla
    string    约束闭环时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.close_time
    string    关闭时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.ipdrr_phase
    string    周期/处置阶段编号
    Preparation|Detection and Analysis|Contain，Eradication& Recovery|Post-Incident-Activity
  data.[N].data_object.simulation
    string    调试字段
  data.[N].data_object.actor
    string    告警调查员
  data.[N].data_object.owner
    string    责任人、服务责任人
  data.[N].data_object.creator
    string    创建人
  data.[N].data_object.close_reason
    string    关闭原因:
    误检 - False detection
    已解决 - Resolved
    重复 - Repeated
    其他 - Other
  data.[N].data_object.close_comment
    string    关闭评论
  data.[N].data_object.alert_list.[N]
    array<string>    告警id
  data.[N].data_object.incident_list.[N]
    array<string>    事件id
  data.[N].data_object.indicator_list.[N]
    array<string>    指标id
  data.[N].data_object.malware.malware_family
    string    恶意家族
  data.[N].data_object.malware.malware_class
    string    恶意软件分类
  data.[N].data_object.system_info
    object    系统信息
  data.[N].data_object.process.[N].process_name
    string    进程名
  data.[N].data_object.process.[N].process_path
    string    进程执行文件路径
  data.[N].data_object.process.[N].process_pid
    integer    进程id
  data.[N].data_object.process.[N].process_uid
    integer    进程用户id
  data.[N].data_object.process.[N].process_cmdline
    string    进程命令行
  data.[N].data_object.process.[N].process_parent_name
    string    父进程名称
  data.[N].data_object.process.[N].process_parent_path
    string    父进程执行文件路径
  data.[N].data_object.process.[N].process_parent_pid
    integer    父进程id
  data.[N].data_object.process.[N].process_parent_uid
    integer    父进程用户id
  data.[N].data_object.process.[N].process_parent_cmdline
    string    父进程命令行
  data.[N].data_object.process.[N].process_child_name
    string    子进程名称
  data.[N].data_object.process.[N].process_child_path
    string    子进程执行文件路径
  data.[N].data_object.process.[N].process_child_pid
    integer    子进程id
  data.[N].data_object.process.[N].process_child_uid
    integer    子进程用户id
  data.[N].data_object.process.[N].process_child_cmdline
    string    子进程命令行
  data.[N].data_object.process.[N].process_launche_time
    string    进程启动时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.process.[N].process_terminate_time
    string    进程结束时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.user_info.[N].user_id
    string    用户uid
  data.[N].data_object.user_info.[N].user_name
    string    用户名称
  data.[N].data_object.file_info.[N].file_path
    string    文件路径/名称
  data.[N].data_object.file_info.[N].file_content
    string    文件内容
  data.[N].data_object.file_info.[N].file_new_path
    string    文件新路径/名称
  data.[N].data_object.file_info.[N].file_hash
    string    文件hash
  data.[N].data_object.file_info.[N].file_md5
    string    文件md5
  data.[N].data_object.file_info.[N].file_sha256
    string    文件sha256
  data.[N].data_object.file_info.[N].file_attr
    string    文件属性
  data.[N].data_object.origin_id
    string    告警事件原始来源id，最大128个字符
  data.[N].data_object.ttd
    integer    检测时间。单位：分钟
  data.[N].data_object.ttr
    integer    响应时间。单位：分钟
  data.[N].data_object.is_auto_closed
    string    是否自动关闭，取值范围：
    AutoClosed - SOAR自动化关闭
    Manual - 人工关闭
  data.[N].data_object.system_alert_table
    object    告警管理列表的布局字段
  data.[N].dataclass_ref.id
    string    数据类唯一标识，UUID格式，最大36个字符
  data.[N].dataclass_ref.name
    string    数据类名称
  data.[N].format_version
    integer    格式版本
  data.[N].id
    string    告警唯一标识，UUID格式，最大36个字符
  data.[N].type
    string    数据类型（SIMULATION--告警, PLAYBOOK--剧本, MANUAL--手动触发,DATA_SOURCE--数据源）
  data.[N].project_id
    string    当前项目的id
  data.[N].update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].version
    integer    版本
  data.[N].workspace_id
    string    当前的工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2021-01-07T12:20:38.861Z+0800",
      "data_object": {
        "actor": "demo_user_name",
        "alert_list": [
          "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        ],
        "alert_type": {
          "alert_type": "Rootkit",
          "category": "Malware"
        },
        "arrive_time": "2021-01-07T12:20:38.861Z+0800",
        "close_comment": "no danger",
        "close_reason": "False detection",
        "close_time": "2021-01-07T12:20:38.861Z+0800",
        "confidence": 4,
        "count": 4,
        "create_time": "2021-01-07T12:20:38.861Z+0800",
        "creator": "demo_user_name",
        "criticality": 4,
        "data_source": {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "source_type": 3
        },
        "description": "This is a demo alert",
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "environment": {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "vendor_type": "demo_vendor"
        },
        "file_info": [
          {
            "file_attr": "demo_attr",
            "file_content": "this is test",
            "file_hash": "demo_hash",
            "file_md5": "demo_md5",
            "file_new_path": "/home/test",
            "file_path": "/home/",
            "file_sha256": "demo_sha256"
          }
        ],
        "first_observed_time": "2021-01-07T12:20:38.861Z+0800",
        "handle_status": "Open",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "incident_list": [
          "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        ],
        "indicator_list": [
          "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        ],
        "ipdrr_phase": "Preparation",
        "is_auto_closed": "Manual",
        "labels": "xxx",
        "last_observed_time": "2021-01-07T12:20:38.861Z+0800",
        "malware": {
          "malware_class": "demo_class",
          "malware_family": "demo_family"
        },
        "network_list": [
          {
            "dest_domain": "xxx",
            "dest_geo": {
              "latitude": 90,
              "longitude": 180
            },
            "dest_ip": "192.168.0.1",
            "dest_port": "1",
            "direction": "IN",
            "protocol": "TCP",
            "src_domain": "xxx",
            "src_geo": {
              "latitude": 90,
              "longitude": 180
            },
            "src_ip": "192.168.0.1",
            "src_port": "1"
          }
        ],
        "origin_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "owner": "demo_user_name",
        "process": [
          {
            "process_cmdline": "sh /home/test.sh",
            "process_name": "test.sh",
            "process_path": "/home/",
            "process_pid": 123,
            "process_uid": 123
          }
        ],
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "remediation": {
          "recommendation": "demo_recommendation",
          "url": "https://xxx"
        },
        "resource_list": [
          {
            "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "ep_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "ep_name": "demo_ep_name",
            "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "name": "demo_resource_name",
            "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "tags": {
              "demo_key": "demo_value"
            },
            "type": "cloudservers"
          }
        ],
        "severity": "Medium",
        "simulation": "false",
        "sla": "2021-01-07T12:20:38.861Z+0800",
        "source_url": "http://xxx",
        "system_info": {},
        "title": "demo_title",
        "ttd": 1,
        "ttr": 1,
        "update_time": "2021-01-07T12:20:38.861Z+0800",
        "user_info": [
          {
            "user_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "user_name": "demo_user_name"
          }
        ],
        "verification_state": "True_Positive",
        "version": "1.0",
        "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
      },
      "dataclass_ref": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "Alert"
      },
      "format_version": 0,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "update_time": "2021-01-07T12:20:38.861Z+0800",
      "version": 0,
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    }
  ],
  "message": "message",
  "page": 0,
  "size": 1,
  "success": true,
  "total": 41
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
