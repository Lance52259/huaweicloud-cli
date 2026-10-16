# CreateIncident

创建事件

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/incidents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --data_object.actor
    optional    string    body    事件调查员
  --data_object.arrive_time
    optional    string    body    接收时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.close_comment
    optional    string    body    关闭评论
  --data_object.close_reason
    optional    string    body    关闭原因:
    误检 - False detection
    已解决 - Resolved
    重复 - Repeated
    其他 - Other
  --data_object.close_time
    optional    string    body    关闭时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.confidence
    optional    integer    body    事件的置信度。置信度的定义旨在说明识别的行为或问题的可能性。
    取值范围：0-100，0表示置信度为0%，100表示置信度为100%
  --data_object.count
    optional    integer    body    事件发生次数
  --data_object.create_time
    optional    string    body    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.creator
    optional    string    body    创建人
  --data_object.criticality
    optional    integer    body    关键性，是指事件涉及的资产的重要性级别。
    取值范围：0-100，0表示资产不关键，100表示最关键资产
  --data_object.data_source.company_name
    optional    string    body    数据源产品所属公司的名称
  --data_object.data_source.domain_id
    optional    string    body    数据源产品所属账号的id
  --data_object.data_source.product_feature
    optional    string    body    产品功能特性名称，用来指明检测到当前事件的产品的功能特性
  --data_object.data_source.product_module
    optional    string    body    检测模块列表
  --data_object.data_source.product_name
    optional    string    body    数据源产品的名称
  --data_object.data_source.project_id
    optional    string    body    数据源产品所属项目的id
  --data_object.data_source.region_id
    optional    string    body    数据源产品所在区域，具体取值范围查看云地区和终端节点定义
  --data_object.data_source.source_type
    optional    integer    body    数据源类型，取值范围如下：
    1 - 云上产品
    2 - 第三方产品
    3 - 租户私有产品
  --data_object.description
    optional    string    body    事件描述信息
  --data_object.domain_id
    optional    string    body    数据投递后，被委托用户的domain_id
  --data_object.environment.cross_workspace_id
    optional    string    body    数据投递前的源工作空间id，在源空间下值为null，投递后为被委托用户的id
  --data_object.environment.domain_id
    optional    string    body    租户id
  --data_object.environment.project_id
    optional    string    body    项目id， 全局服务默认null
  --data_object.environment.region_id
    optional    string    body    区域id，全局服务global
  --data_object.environment.vendor_type
    optional    string    body    环境供应商
  --data_object.file_info.[N].file_attr
    optional    string    body    文件属性
  --data_object.file_info.[N].file_content
    optional    string    body    文件内容
  --data_object.file_info.[N].file_hash
    optional    string    body    文件hash
  --data_object.file_info.[N].file_md5
    optional    string    body    文件md5
  --data_object.file_info.[N].file_new_path
    optional    string    body    文件新路径/名称
  --data_object.file_info.[N].file_path
    optional    string    body    文件路径/名称
  --data_object.file_info.[N].file_sha256
    optional    string    body    文件sha256
  --data_object.first_observed_time
    optional    string    body    首次发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.handle_status
    optional    string    body    事件处理状态，可选类型如下：
    Open – 打开，默认
    Block – 阻塞
    Closed – 关闭
    默认填写Open
  --data_object.id
    optional    string    body    事件唯一标识，UUID格式，最大36个字符
  --data_object.incident_type.category
    optional    string    body    类别
  --data_object.incident_type.incident_type
    optional    string    body    事件类型
  --data_object.ipdrr_phase
    optional    string    body    周期/处置阶段编号
    Preparation|Detection and Analysis|Contain，Eradication& Recovery|Post-Incident-Activity
  --data_object.labels
    optional    string    body    标签，仅展示
  --data_object.last_observed_time
    optional    string    body    最近发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.malware.malware_class
    optional    string    body    恶意软件分类
  --data_object.malware.malware_family
    optional    string    body    恶意家族
  --data_object.network_list.[N].dest_domain
    optional    string    body    目的域名
  --data_object.network_list.[N].dest_geo.city_code
    optional    string    body    城市编码
  --data_object.network_list.[N].dest_geo.country_code
    optional    string    body    国家编码，参考ISO 3166-1 alpha-2，例如：CN | US | DE | IT | SG
  --data_object.network_list.[N].dest_geo.latitude
    optional    number    body    纬度
  --data_object.network_list.[N].dest_geo.longitude
    optional    number    body    经度
  --data_object.network_list.[N].dest_ip
    optional    string    body    目的IP地址
  --data_object.network_list.[N].dest_port
    optional    string    body    目的端口，0–65535
  --data_object.network_list.[N].direction
    optional    string    body    方向，取值范围：IN | OUT
  --data_object.network_list.[N].protocol
    optional    string    body    协议，包含7层和4层的协议
    参考：IANA registered name
    https://www.iana.org/assignments/protocol-numbers/protocol-numbers.xhtml
  --data_object.network_list.[N].src_domain
    optional    string    body    源域名
  --data_object.network_list.[N].src_geo.city_code
    optional    string    body    城市编码
  --data_object.network_list.[N].src_geo.country_code
    optional    string    body    国家编码，参考ISO 3166-1 alpha-2，例如：CN | US | DE | IT | SG
  --data_object.network_list.[N].src_geo.latitude
    optional    number    body    纬度
  --data_object.network_list.[N].src_geo.longitude
    optional    number    body    经度
  --data_object.network_list.[N].src_ip
    optional    string    body    源IP地址
  --data_object.network_list.[N].src_port
    optional    integer    body    源端口，0–65535
  --data_object.owner
    optional    string    body    责任人、服务责任人
  --data_object.process.[N].process_child_cmdline
    optional    string    body    子进程命令行
  --data_object.process.[N].process_child_name
    optional    string    body    子进程名称
  --data_object.process.[N].process_child_path
    optional    string    body    子进程执行文件路径
  --data_object.process.[N].process_child_pid
    optional    integer    body    子进程id
  --data_object.process.[N].process_child_uid
    optional    integer    body    子进程用户id
  --data_object.process.[N].process_cmdline
    optional    string    body    进程命令行
  --data_object.process.[N].process_launche_time
    optional    string    body    进程启动时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.process.[N].process_name
    optional    string    body    进程名
  --data_object.process.[N].process_parent_cmdline
    optional    string    body    父进程命令行
  --data_object.process.[N].process_parent_name
    optional    string    body    父进程名称
  --data_object.process.[N].process_parent_path
    optional    string    body    父进程执行文件路径
  --data_object.process.[N].process_parent_pid
    optional    integer    body    父进程id
  --data_object.process.[N].process_parent_uid
    optional    integer    body    父进程用户id
  --data_object.process.[N].process_path
    optional    string    body    进程执行文件路径
  --data_object.process.[N].process_pid
    optional    integer    body    进程id
  --data_object.process.[N].process_terminate_time
    optional    string    body    进程结束时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.process.[N].process_uid
    optional    integer    body    进程用户id
  --data_object.region_id
    optional    string    body    数据投递后，被委托用户的region_id
  --data_object.remediation.recommendation
    optional    string    body    推荐处理方法
  --data_object.remediation.url
    optional    string    body    链接，指向该事件的一般修复信息。该URL必须可以从公网访问，不需要提供凭证
  --data_object.resource_list.[N].domain_id
    optional    string    body    资产所属账号ID，UUID格式
  --data_object.resource_list.[N].ep_id
    optional    string    body    企业项目id
  --data_object.resource_list.[N].ep_name
    optional    string    body    企业项目名称
  --data_object.resource_list.[N].id
    optional    string    body    云服务资产id
  --data_object.resource_list.[N].name
    optional    string    body    资产名称
  --data_object.resource_list.[N].project_id
    optional    string    body    资产所属项目ID，UUID格式
  --data_object.resource_list.[N].provider
    optional    string    body    云服务名称；引用云RMS provider字段
  --data_object.resource_list.[N].region_id
    optional    string    body    区域；按照云regionId填写
  --data_object.resource_list.[N].tags
    optional    string    body    资产标签
    1、最多50个key/values对
    2、values：最大255字符，取值范围：字母数字,空格,+, -, =, ., _, :, /,@
  --data_object.resource_list.[N].type
    optional    string    body    资产类型(cloudservers;servers;vm;pm;instances;publicips;ip;website;vpcs;securityGroups;device)
  --data_object.severity
    optional    string    body    严重性等级，取值范围：Tips | Low | Medium | High | Fatal
    说明：
    0: Tips – 未发现任何问题。
    1: Low – 无需针对问题执行任何操作。
    2: Medium – 问题需要处理，但不紧急。
    3: High – 问题必须优先处理。
    4: Fatal – 问题必须立即处理，以防止产生进一步的损害
  --data_object.simulation
    optional    string    body    调试字段
  --data_object.sla
    optional    string    body    约束闭环时间：设置风险接受持续时间。格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.source_url
    optional    string    body    事件URL链接，指向数据源产品中有关当前事件说明的页面
  --data_object.system_alert_table
    optional    object    body    事件管理列表的布局字段
  --data_object.system_info
    optional    object    body    系统信息
  --data_object.title
    optional    string    body    事件标题
  --data_object.update_time
    optional    string    body    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  --data_object.user_info.[N].user_id
    optional    string    body    用户uid
  --data_object.user_info.[N].user_name
    optional    string    body    用户名称
  --data_object.verification_state
    optional    string    body    验证状态，标识事件的准确性。可选类型如下：
    Unknown – 未知
    True_Positive – 确认
    False_Positive – 误报
    默认填写Unknown
  --data_object.version
    optional    string    body    事件对象的版本，该字段的值必须为云SSA服务确定的官方发布版本之一
  --data_object.workspace_id
    optional    string    body    当前的工作空间id
```

## 请求示例

1. 执行 `hcloud SecMaster CreateIncident/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateIncident/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_object": {
      "actor": "value",
      "arrive_time": "value",
      "close_comment": "value",
      "close_reason": "value",
      "close_time": "value",
      "confidence": 1,
      "count": 1,
      "create_time": "value",
      "creator": "value",
      "criticality": 1,
      "data_source": {
        "company_name": "value",
        "domain_id": "value",
        "product_feature": "value",
        "product_module": "value",
        "product_name": "value",
        "project_id": "value",
        "region_id": "value",
        "source_type": 1
      },
      "description": "value",
      "domain_id": "value",
      "environment": {
        "cross_workspace_id": "value",
        "domain_id": "value",
        "project_id": "value",
        "region_id": "value",
        "vendor_type": "value"
      },
      "file_info": [
        {
          "file_attr": "value",
          "file_content": "value",
          "file_hash": "value",
          "file_md5": "value",
          "file_new_path": "value",
          "file_path": "value",
          "file_sha256": "value"
        }
      ],
      "first_observed_time": "value",
      "handle_status": "value",
      "id": "value",
      "incident_type": {
        "category": "value",
        "incident_type": "value"
      },
      "ipdrr_phase": "value",
      "labels": "value",
      "last_observed_time": "value",
      "malware": {
        "malware_class": "value",
        "malware_family": "value"
      },
      "network_list": [
        {
          "dest_domain": "value",
          "dest_geo": {
            "city_code": "value",
            "country_code": "value",
            "latitude": 1,
            "longitude": 1
          },
          "dest_ip": "value",
          "dest_port": "value",
          "direction": "value",
          "protocol": "value",
          "src_domain": "value",
          "src_geo": {
            "city_code": "value",
            "country_code": "value",
            "latitude": 1,
            "longitude": 1
          },
          "src_ip": "value",
          "src_port": 1
        }
      ],
      "owner": "value",
      "process": [
        {
          "process_child_cmdline": "value",
          "process_child_name": "value",
          "process_child_path": "value",
          "process_child_pid": 1,
          "process_child_uid": 1,
          "process_cmdline": "value",
          "process_launche_time": "value",
          "process_name": "value",
          "process_parent_cmdline": "value",
          "process_parent_name": "value",
          "process_parent_path": "value",
          "process_parent_pid": 1,
          "process_parent_uid": 1,
          "process_path": "value",
          "process_pid": 1,
          "process_terminate_time": "value",
          "process_uid": 1
        }
      ],
      "region_id": "value",
      "remediation": {
        "recommendation": "value",
        "url": "value"
      },
      "resource_list": [
        {
          "domain_id": "value",
          "ep_id": "value",
          "ep_name": "value",
          "id": "value",
          "name": "value",
          "project_id": "value",
          "provider": "value",
          "region_id": "value",
          "tags": "value",
          "type": "value"
        }
      ],
      "severity": "value",
      "simulation": "value",
      "sla": "value",
      "source_url": "value",
      "system_alert_table": "value",
      "system_info": "value",
      "title": "value",
      "update_time": "value",
      "user_info": [
        {
          "user_id": "value",
          "user_name": "value"
        }
      ],
      "verification_state": "value",
      "version": "value",
      "workspace_id": "value"
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateIncident/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.create_time
    string    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.version
    string    事件对象的版本，该字段的值必须为云SSA服务确定的官方发布版本之一
  data.data_object.id
    string    事件唯一标识，UUID格式，最大36个字符
  data.data_object.domain_id
    string    数据投递后，被委托用户的domain_id
  data.data_object.region_id
    string    数据投递后，被委托用户的region_id
  data.data_object.workspace_id
    string    当前的工作空间id
  data.data_object.labels
    string    标签，仅展示
  data.data_object.environment.vendor_type
    string    环境供应商
  data.data_object.environment.domain_id
    string    租户id
  data.data_object.environment.region_id
    string    区域id，全局服务global
  data.data_object.environment.cross_workspace_id
    string    数据投递前的源工作空间id，在源空间下值为null，投递后为被委托用户的id
  data.data_object.environment.project_id
    string    项目id， 全局服务默认null
  data.data_object.data_source.source_type
    integer    数据源类型，取值范围如下：
    1 - 云上产品
    2 - 第三方产品
    3 - 租户私有产品
  data.data_object.data_source.domain_id
    string    数据源产品所属账号的id
  data.data_object.data_source.project_id
    string    数据源产品所属项目的id
  data.data_object.data_source.region_id
    string    数据源产品所在区域，具体取值范围查看云地区和终端节点定义
  data.data_object.data_source.company_name
    string    数据源产品所属公司的名称
  data.data_object.data_source.product_name
    string    数据源产品的名称
  data.data_object.data_source.product_feature
    string    产品功能特性名称，用来指明检测到当前事件的产品的功能特性
  data.data_object.data_source.product_module
    string    检测模块列表
  data.data_object.first_observed_time
    string    首次发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.last_observed_time
    string    最近发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.create_time
    string    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.arrive_time
    string    接收时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.title
    string    事件标题
  data.data_object.description
    string    事件描述信息
  data.data_object.source_url
    string    事件URL链接，指向数据源产品中有关当前事件说明的页面
  data.data_object.count
    integer    事件发生次数
  data.data_object.confidence
    integer    事件的置信度。置信度的定义旨在说明识别的行为或问题的可能性。
    取值范围：0-100，0表示置信度为0%，100表示置信度为100%
  data.data_object.severity
    string    严重性等级，取值范围：Tips | Low | Medium | High | Fatal
    说明：
    0: Tips – 未发现任何问题。
    1: Low – 无需针对问题执行任何操作。
    2: Medium – 问题需要处理，但不紧急。
    3: High – 问题必须优先处理。
    4: Fatal – 问题必须立即处理，以防止产生进一步的损害
  data.data_object.criticality
    integer    关键性，是指事件涉及的资产的重要性级别。
    取值范围：0-100，0表示资产不关键，100表示最关键资产
  data.data_object.incident_type.category
    string    类别
  data.data_object.incident_type.incident_type
    string    事件类型
  data.data_object.network_list.[N].direction
    string    方向，取值范围：IN | OUT
  data.data_object.network_list.[N].protocol
    string    协议，包含7层和4层的协议
    参考：IANA registered name
    https://www.iana.org/assignments/protocol-numbers/protocol-numbers.xhtml
  data.data_object.network_list.[N].src_ip
    string    源IP地址
  data.data_object.network_list.[N].src_port
    integer    源端口，0–65535
  data.data_object.network_list.[N].src_domain
    string    源域名
  data.data_object.network_list.[N].src_geo.latitude
    number    纬度
  data.data_object.network_list.[N].src_geo.longitude
    number    经度
  data.data_object.network_list.[N].src_geo.city_code
    string    城市编码
  data.data_object.network_list.[N].src_geo.country_code
    string    国家编码，参考ISO 3166-1 alpha-2，例如：CN | US | DE | IT | SG
  data.data_object.network_list.[N].dest_ip
    string    目的IP地址
  data.data_object.network_list.[N].dest_port
    string    目的端口，0–65535
  data.data_object.network_list.[N].dest_domain
    string    目的域名
  data.data_object.network_list.[N].dest_geo.latitude
    number    纬度
  data.data_object.network_list.[N].dest_geo.longitude
    number    经度
  data.data_object.network_list.[N].dest_geo.city_code
    string    城市编码
  data.data_object.network_list.[N].dest_geo.country_code
    string    国家编码，参考ISO 3166-1 alpha-2，例如：CN | US | DE | IT | SG
  data.data_object.resource_list.[N].id
    string    云服务资产id
  data.data_object.resource_list.[N].name
    string    资产名称
  data.data_object.resource_list.[N].type
    string    资产类型(cloudservers;servers;vm;pm;instances;publicips;ip;website;vpcs;securityGroups;device)
  data.data_object.resource_list.[N].provider
    string    云服务名称；引用云RMS provider字段
  data.data_object.resource_list.[N].region_id
    string    区域；按照云regionId填写
  data.data_object.resource_list.[N].domain_id
    string    资产所属账号ID，UUID格式
  data.data_object.resource_list.[N].project_id
    string    资产所属项目ID，UUID格式
  data.data_object.resource_list.[N].ep_id
    string    企业项目id
  data.data_object.resource_list.[N].ep_name
    string    企业项目名称
  data.data_object.resource_list.[N].tags
    string    资产标签
    1、最多50个key/values对
    2、values：最大255字符，取值范围：字母数字,空格,+, -, =, ., _, :, /,@
  data.data_object.remediation.recommendation
    string    推荐处理方法
  data.data_object.remediation.url
    string    链接，指向该事件的一般修复信息。该URL必须可以从公网访问，不需要提供凭证
  data.data_object.verification_state
    string    验证状态，标识事件的准确性。可选类型如下：
    Unknown – 未知
    True_Positive – 确认
    False_Positive – 误报
    默认填写Unknown
  data.data_object.handle_status
    string    事件处理状态，可选类型如下：
    Open – 打开，默认
    Block – 阻塞
    Closed – 关闭
    默认填写Open
  data.data_object.sla
    string    约束闭环时间：设置风险接受持续时间。格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.close_time
    string    关闭时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.ipdrr_phase
    string    周期/处置阶段编号
    Preparation|Detection and Analysis|Contain，Eradication& Recovery|Post-Incident-Activity
  data.data_object.simulation
    string    调试字段
  data.data_object.actor
    string    事件调查员
  data.data_object.owner
    string    责任人、服务责任人
  data.data_object.creator
    string    创建人
  data.data_object.close_reason
    string    关闭原因:
    误检 - False detection
    已解决 - Resolved
    重复 - Repeated
    其他 - Other
  data.data_object.close_comment
    string    关闭评论
  data.data_object.malware.malware_family
    string    恶意家族
  data.data_object.malware.malware_class
    string    恶意软件分类
  data.data_object.system_info
    object    系统信息
  data.data_object.process.[N].process_name
    string    进程名
  data.data_object.process.[N].process_path
    string    进程执行文件路径
  data.data_object.process.[N].process_pid
    integer    进程id
  data.data_object.process.[N].process_uid
    integer    进程用户id
  data.data_object.process.[N].process_cmdline
    string    进程命令行
  data.data_object.process.[N].process_parent_name
    string    父进程名称
  data.data_object.process.[N].process_parent_path
    string    父进程执行文件路径
  data.data_object.process.[N].process_parent_pid
    integer    父进程id
  data.data_object.process.[N].process_parent_uid
    integer    父进程用户id
  data.data_object.process.[N].process_parent_cmdline
    string    父进程命令行
  data.data_object.process.[N].process_child_name
    string    子进程名称
  data.data_object.process.[N].process_child_path
    string    子进程执行文件路径
  data.data_object.process.[N].process_child_pid
    integer    子进程id
  data.data_object.process.[N].process_child_uid
    integer    子进程用户id
  data.data_object.process.[N].process_child_cmdline
    string    子进程命令行
  data.data_object.process.[N].process_launche_time
    string    进程启动时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.process.[N].process_terminate_time
    string    进程结束时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object.user_info.[N].user_id
    string    用户uid
  data.data_object.user_info.[N].user_name
    string    用户名称
  data.data_object.file_info.[N].file_path
    string    文件路径/名称
  data.data_object.file_info.[N].file_content
    string    文件内容
  data.data_object.file_info.[N].file_new_path
    string    文件新路径/名称
  data.data_object.file_info.[N].file_hash
    string    文件hash
  data.data_object.file_info.[N].file_md5
    string    文件md5
  data.data_object.file_info.[N].file_sha256
    string    文件sha256
  data.data_object.file_info.[N].file_attr
    string    文件属性
  data.data_object.system_alert_table
    object    事件管理列表的布局字段
  data.dataclass_ref.id
    string    数据类唯一标识，UUID格式，最大36个字符
  data.dataclass_ref.name
    string    数据类名称
  data.format_version
    integer    格式版本
  data.id
    string    事件唯一标识，UUID格式，最大36个字符
  data.project_id
    string    当前项目的id
  data.update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为告警发生时区，无法解析时区的时间，默认时区填东八区
  data.version
    integer    版本
  data.workspace_id
    string    当前的工作空间id
  data.type
    string    数据类型（SIMULATION--告警, PLAYBOOK--剧本, MANUAL--手动触发,DATA_SOURCE--数据源）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2021-01-07T12:20:38.861Z+0800",
    "data_object": {
      "actor": "demo_user_name",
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
      "description": "This is a demo incident",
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
      "incident_type": {
        "category": "Malware",
        "incident_type": "Rootkit"
      },
      "ipdrr_phase": "Preparation",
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
      "name": "Incident"
    },
    "format_version": 0,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "update_time": "2021-01-07T12:20:38.861Z+0800",
    "version": 0,
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "message": "message"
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
