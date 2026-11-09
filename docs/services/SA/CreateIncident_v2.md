# CreateIncident

创建事件

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/incidents`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    ID of workspace
  --data_object.actor
    optional    string    body    委托人
  --data_object.arrive_time
    optional    string    body    Update time
  --data_object.chop_phase
    optional    string    body    周期/处置阶段编号
  --data_object.close_comment
    optional    string    body    关闭原因
  --data_object.close_reason
    optional    string    body    关闭原因
  --data_object.close_time
    optional    string    body    Create time
  --data_object.confidence
    optional    integer    body    置信度
  --data_object.count
    optional    integer    body    事件发生次数
  --data_object.create_time
    optional    string    body    Create time
  --data_object.criticality
    optional    integer    body    关键性，是指事件涉及的资源的重要性级别。
  --data_object.cteator
    optional    string    body    The name, display only
  --data_object.data_source.domain_id
    optional    string    body    Id value
  --data_object.data_source.product_feature
    optional    string    body    Id value
  --data_object.data_source.product_name
    optional    string    body    Id value
  --data_object.data_source.project_id
    optional    string    body    Id value
  --data_object.data_source.region_id
    optional    string    body    Id value
  --data_object.data_source.source_type
    optional    integer    body    current page count
  --data_object.description
    optional    string    body    The description, display only
  --data_object.environment.domain_id
    optional    string    body    Id value
  --data_object.environment.project_id
    optional    string    body    Id value
  --data_object.environment.region_id
    optional    string    body    Id value
  --data_object.environment.vendor_type
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_attr
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_content
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_hash
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_md5
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_new_path
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_path
    optional    string    body    The name, display only
  --data_object.file_info.[N].file_sha256
    optional    string    body    The name, display only
  --data_object.first_observed_time
    optional    string    body    Update time
  --data_object.handle_status
    optional    string    body    事件处理状态
  --data_object.id
    optional    string    body    Id value
  --data_object.incident_type.category
    optional    string    body    Id value
  --data_object.incident_type.id
    optional    string    body    Id value
  --data_object.incident_type.incident_type
    optional    string    body    Id value
  --data_object.incident_type.layoutId
    optional    string    body    Id value
  --data_object.ipdrr_phase
    optional    string    body    周期/处置阶段编号
  --data_object.labels
    optional    string    body    The label, display only
  --data_object.last_observed_time
    optional    string    body    Update time
  --data_object.malware.malware_class
    optional    string    body    恶意软件分类
  --data_object.malware.malware_family
    optional    string    body    恶意家族
  --data_object.network_list.[N].dest_domain
    optional    string    body    目的域名，最大128个字符
  --data_object.network_list.[N].dest_geo
    optional    object    body    目的IP的地理位置信息
  --data_object.network_list.[N].dest_ip
    optional    string    body    目的IP地址
  --data_object.network_list.[N].dest_port
    optional    string    body    目的端口，0–65535
  --data_object.network_list.[N].direction
    optional    object    body    方向，取值范围：IN | OUT
  --data_object.network_list.[N].protocol
    optional    string    body    协议，参考：IANA registered name
  --data_object.network_list.[N].src_domain
    optional    string    body    源域名，最大128个字符
  --data_object.network_list.[N].src_geo
    optional    object    body    源IP的地理位置信息
  --data_object.network_list.[N].src_ip
    optional    string    body    源IP地址
  --data_object.network_list.[N].src_port
    optional    string    body    源端口，0–65535
  --data_object.owner
    optional    string    body    The name, display only
  --data_object.ppdr_phase
    optional    string    body    周期/处置阶段编号
  --data_object.process.[N].process_cmdline
    optional    string    body    The name, display only
  --data_object.process.[N].process_name
    optional    string    body    The name, display only
  --data_object.process.[N].process_path
    optional    string    body    The name, display only
  --data_object.process.[N].process_pid
    optional    string    body    Id value
  --data_object.process.[N].process_uid
    optional    string    body    Id value
  --data_object.remediation.recommendation
    optional    string    body    The name, display only
  --data_object.remediation.url
    optional    string    body    The name, display only
  --data_object.resource_list.[N].domain_id
    optional    string    body    Id value
  --data_object.resource_list.[N].ep_id
    optional    string    body    Id value
  --data_object.resource_list.[N].ep_name
    optional    string    body    The name, display only
  --data_object.resource_list.[N].id
    optional    string    body    Id value
  --data_object.resource_list.[N].name
    optional    string    body    The name, display only
  --data_object.resource_list.[N].project_id
    optional    string    body    Id value
  --data_object.resource_list.[N].region_id
    optional    string    body    Id value
  --data_object.resource_list.[N].tags
    optional    string    body    Id value
  --data_object.resource_list.[N].type
    optional    string    body    The name, display only
  --data_object.serverity
    optional    string    body    严重性等级
  --data_object.severity
    optional    string    body    严重性等级
  --data_object.simulation
    optional    string    body    是否为调试事件.
  --data_object.sla
    optional    integer    body    sla
  --data_object.source_url
    optional    string    body    事件URL链接
  --data_object.system_incident_table
    optional    object    body    系统信息
  --data_object.system_info
    optional    object    body    系统信息
  --data_object.title
    optional    string    body    The name, display only
  --data_object.update_time
    optional    string    body    Create time
  --data_object.user_info.[N].user_id
    optional    string    body    Id value
  --data_object.user_info.[N].user_name
    optional    string    body    The name, display only
  --data_object.verification_state
    optional    string    body    验证状态
  --data_object.version
    optional    string    body    版本
  --data_object.workspace_id
    optional    string    body    workspace id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA CreateIncident/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CreateIncident/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_object": {
      "actor": "刘一博",
      "arrive_time": "2021-01-30T23:00:00Z+0800",
      "chop_phase": "Prepartion|Detection and Analysis|Containm，Eradication\u0026 Recovery| Post-Incident-Activity",
      "close_comment": "误检;已解决;重复;其他",
      "close_reason": "误检;已解决;重复;其他",
      "close_time": "2021-01-30T23:00:00Z+0800",
      "confidence": 4,
      "count": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "criticality": 4,
      "cteator": "MyXXX",
      "data_source": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "product_feature": "test",
        "product_name": "test",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 3
      },
      "description": "This my XXXX",
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "MyXXX"
      },
      "file_info": [
        {
          "file_attr": "MyXXX",
          "file_content": "MyXXX",
          "file_hash": "MyXXX",
          "file_md5": "MyXXX",
          "file_new_path": "MyXXX",
          "file_path": "MyXXX",
          "file_sha256": "MyXXX"
        }
      ],
      "first_observed_time": "2021-01-30T23:00:00Z+0800",
      "handle_status": "Open – 打开，Block – 阻塞，Closed – 关闭。默认填写Open",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "incident_type": {
        "category": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "incident_type": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "layoutId": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
      },
      "ipdrr_phase": "Prepartion|Detection and Analysis|Containm，Eradication\u0026 Recovery| Post-Incident-Activity",
      "labels": "MyXXX",
      "last_observed_time": "2021-01-30T23:00:00Z+0800",
      "malware": {
        "malware_class": "恶意占用内存",
        "malware_family": "family"
      },
      "network_list": [
        {
          "dest_domain": "xxx",
          "dest_geo": "xxx",
          "dest_ip": "192.168.0.1",
          "dest_port": "1",
          "direction": "IN",
          "protocol": "TCP",
          "src_domain": "xxx",
          "src_geo": "xxx",
          "src_ip": "192.168.0.1",
          "src_port": "1"
        }
      ],
      "owner": "MyXXX",
      "ppdr_phase": "Prepartion|Detection and Analysis|Containm，Eradication\u0026 Recovery| Post-Incident-Activity",
      "process": [
        {
          "process_cmdline": "MyXXX",
          "process_name": "MyXXX",
          "process_path": "MyXXX",
          "process_pid": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "process_uid": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        }
      ],
      "remediation": {
        "recommendation": "MyXXX",
        "url": "MyXXX"
      },
      "resource_list": [
        {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "ep_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "ep_name": "MyXXX",
          "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "name": "MyXXX",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "tags": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "type": "MyXXX"
        }
      ],
      "serverity": "TIPS",
      "severity": "TIPS",
      "simulation": "false",
      "sla": 60000,
      "source_url": "http://xxx",
      "system_incident_table": "value",
      "system_info": "value",
      "title": "MyXXX",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "user_info": [
        {
          "user_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "user_name": "MyXXX"
        }
      ],
      "verification_state": "Unknown – 未知，True_Positive – 确认，False_Positive – 误报。默认填写Unknown",
      "version": "1.0",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    }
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
hcloud SA CreateIncident/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    string    -
  data.create_time
    string    Create time
  data.data_object
    string    -
  data.data_object.actor
    string    委托人
  data.data_object.arrive_time
    string    Update time
  data.data_object.chop_phase
    string    周期/处置阶段编号
  data.data_object.close_comment
    string    关闭原因
  data.data_object.close_reason
    string    关闭原因
  data.data_object.close_time
    string    Create time
  data.data_object.confidence
    integer    置信度
  data.data_object.count
    integer    事件发生次数
  data.data_object.create_time
    string    Create time
  data.data_object.criticality
    integer    关键性，是指事件涉及的资源的重要性级别。
  data.data_object.cteator
    string    The name, display only
  data.data_object.datasource
    object    数据源信息
  data.data_object.datasource.domain_id
    string    Id value
  data.data_object.datasource.project_id
    string    Id value
  data.data_object.datasource.region_id
    string    Id value
  data.data_object.datasource.source_type
    integer    current page count
  data.data_object.description
    string    The description, display only
  data.data_object.environment
    object    环境信息
  data.data_object.environment.domain_id
    string    Id value
  data.data_object.environment.project_id
    string    Id value
  data.data_object.environment.region_id
    string    Id value
  data.data_object.environment.vendor_type
    string    The name, display only
  data.data_object.file_info
    array    文件信息
  data.data_object.file_info.file_attr
    string    The name, display only
  data.data_object.file_info.file_content
    string    The name, display only
  data.data_object.file_info.file_hash
    string    The name, display only
  data.data_object.file_info.file_md5
    string    The name, display only
  data.data_object.file_info.file_new_path
    string    The name, display only
  data.data_object.file_info.file_path
    string    The name, display only
  data.data_object.file_info.file_sha256
    string    The name, display only
  data.data_object.first_observed_time
    string    Update time
  data.data_object.handle_status
    string    事件处理状态
  data.data_object.id
    string    Id value
  data.data_object.incident_type
    object    事件分类
  data.data_object.ipdrr_phase
    string    周期/处置阶段编号
  data.data_object.last_observed_time
    string    Update time
  data.data_object.malware
    object    恶意软件
  data.data_object.malware.malware_class
    string    恶意软件分类
  data.data_object.malware.malware_family
    string    恶意家族
  data.data_object.network_list
    array    network_list
  data.data_object.network_list.dest_domain
    string    目的域名，最大128个字符
  data.data_object.network_list.dest_geo
    object    目的IP的地理位置信息
  data.data_object.network_list.dest_ip
    string    目的IP地址
  data.data_object.network_list.dest_port
    string    目的端口，0–65535
  data.data_object.network_list.direction
    object    方向，取值范围：IN | OUT
  data.data_object.network_list.protocol
    string    协议，参考：IANA registered name
  data.data_object.network_list.src_domain
    string    源域名，最大128个字符
  data.data_object.network_list.src_geo
    object    源IP的地理位置信息
  data.data_object.network_list.src_ip
    string    源IP地址
  data.data_object.network_list.src_port
    string    源端口，0–65535
  data.data_object.owner
    string    The name, display only
  data.data_object.ppdr_phase
    string    周期/处置阶段编号
  data.data_object.process
    array    进程信息
  data.data_object.process.process_cmdline
    string    The name, display only
  data.data_object.process.process_name
    string    The name, display only
  data.data_object.process.process_path
    string    The name, display only
  data.data_object.process.process_pid
    string    Id value
  data.data_object.process.process_uid
    string    Id value
  data.data_object.remediation
    object    补救措施
  data.data_object.remediation.recommendation
    string    The name, display only
  data.data_object.remediation.url
    string    The name, display only
  data.data_object.resource_list
    array    network_list
  data.data_object.resource_list.domain_id
    string    Id value
  data.data_object.resource_list.ep_id
    string    Id value
  data.data_object.resource_list.ep_name
    string    The name, display only
  data.data_object.resource_list.id
    string    Id value
  data.data_object.resource_list.name
    string    The name, display only
  data.data_object.resource_list.project_id
    string    Id value
  data.data_object.resource_list.region_id
    string    Id value
  data.data_object.resource_list.tags
    string    Id value
  data.data_object.resource_list.type
    string    The name, display only
  data.data_object.serverity
    string    严重性等级
  data.data_object.simulation
    string    是否为调试事件.
  data.data_object.sla
    integer    sla
  data.data_object.source_url
    string    事件URL链接
  data.data_object.system_incident_table
    object    系统信息
  data.data_object.system_info
    object    系统信息
  data.data_object.title
    string    The name, display only
  data.data_object.update_time
    string    Create time
  data.data_object.user_info
    array    用户信息
  data.data_object.user_info.user_id
    string    Id value
  data.data_object.user_info.user_name
    string    The name, display only
  data.data_object.verification_state
    string    验证状态
  data.data_object.version
    string    版本
  data.data_object.workspace_id
    string    workspace id
  data.dataclass
    object    dataclass对象
  data.dataclass.id
    string    Id value
  data.dataclass.name
    string    The name, display only
  data.dataclass_id
    string    Id value
  data.layout_id
    string    Id value
  data.name
    string    The name, display only
  data.project_id
    string    Id value
  data.type
    string    The name, display only
  data.update_time
    string    Update time
  data.workspace_id
    string    Id value
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "create_time": "2021-01-30T23:00:00Z+0800",
    "data_object": {
      "actor": "刘一博",
      "arrive_time": "2021-01-30T23:00:00Z+0800",
      "chop_phase": "Prepartion|Detection and Analysis|Containm，Eradication\u0026 Recovery| Post-Incident-Activity",
      "close_comment": "误检;已解决;重复;其他",
      "close_reason": "误检;已解决;重复;其他",
      "close_time": "2021-01-30T23:00:00Z+0800",
      "confidence": 4,
      "count": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "criticality": 4,
      "cteator": "MyXXX",
      "datasource": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 3
      },
      "description": "This my XXXX",
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "MyXXX"
      },
      "file_info": [
        {
          "file_attr": "MyXXX",
          "file_content": "MyXXX",
          "file_hash": "MyXXX",
          "file_md5": "MyXXX",
          "file_new_path": "MyXXX",
          "file_path": "MyXXX",
          "file_sha256": "MyXXX"
        }
      ],
      "first_observed_time": "2021-01-30T23:00:00Z+0800",
      "handle_status": "Open – 打开，Block – 阻塞，Closed – 关闭。默认填写Open",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "incident_type": {},
      "ipdrr_phase": "Prepartion|Detection and Analysis|Containm，Eradication\u0026 Recovery| Post-Incident-Activity",
      "last_observed_time": "2021-01-30T23:00:00Z+0800",
      "malware": {
        "malware_class": "恶意占用内存",
        "malware_family": "family"
      },
      "network_list": [
        {
          "dest_domain": "xxx",
          "dest_geo": "xxx",
          "dest_ip": "192.168.0.1",
          "dest_port": "1",
          "direction": "IN",
          "protocol": "TCP",
          "src_domain": "xxx",
          "src_geo": "xxx",
          "src_ip": "192.168.0.1",
          "src_port": "1"
        }
      ],
      "owner": "MyXXX",
      "ppdr_phase": "Prepartion|Detection and Analysis|Containm，Eradication\u0026 Recovery| Post-Incident-Activity",
      "process": [
        {
          "process_cmdline": "MyXXX",
          "process_name": "MyXXX",
          "process_path": "MyXXX",
          "process_pid": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "process_uid": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        }
      ],
      "remediation": {
        "recommendation": "MyXXX",
        "url": "MyXXX"
      },
      "resource_list": [
        {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "ep_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "ep_name": "MyXXX",
          "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "name": "MyXXX",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "tags": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "type": "MyXXX"
        }
      ],
      "serverity": "TIPS",
      "simulation": "false",
      "sla": 60000,
      "source_url": "http://xxx",
      "system_incident_table": {},
      "system_info": {},
      "title": "MyXXX",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "user_info": [
        {
          "user_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "user_name": "MyXXX"
        }
      ],
      "verification_state": "Unknown – 未知，True_Positive – 确认，False_Positive – 误报。默认填写Unknown",
      "version": "1.0",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    },
    "dataclass": {
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "MyXXX"
    },
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "name": "MyXXX",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "type": "MyXXX",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "message": "Error message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
