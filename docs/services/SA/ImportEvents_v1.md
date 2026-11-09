# ImportEvents

批量数据上报，每批次最多不超过50条。

- 云服务：SA（SA）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/events/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --events.[N].count
    required    integer    body    事件发生次数，默认为1，必填。
  --events.[N].create_time
    required    string    body    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区。
  --events.[N].data_source.company_name
    required    string    body    数据源产品所属公司的名称。
  --events.[N].data_source.product_name
    required    string    body    数据源产品的名称。
  --events.[N].description
    required    string    body    事件描述信息，最大1024个字符
  --events.[N].environment.domain_id
    required    string    body    租户账号ID，用来标识事件所属租户。
  --events.[N].environment.type
    required    string    body    环境供应商，HWCP/HWC/AWS/Azure/GCP等。
  --events.[N].event_id
    required    string    body    事件唯一标识，UUID格式。
  --events.[N].first_observed_time
    required    string    body    首次发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区。
  --events.[N].handle_status
    required    string    body    事件处理状态，New/Ignored/Resolved；默认New。
  --events.[N].resource.domain_id
    required    string    body    资源所属租户账号ID。
  --events.[N].resource.id
    required    string    body    资源ID。
  --events.[N].resource.name
    required    string    body    资源名称；最大长度255个字符。
  --events.[N].resource.provider
    required    string    body    云服务名称。
  --events.[N].resource.type
    required    string    body    资源类型。
  --events.[N].severity.label
    required    string    body    严重性等级取值范围：TIPS、LOW、MEDIUM、HIGH、FATAL。
    TIPS：未发现任何问题。
    LOW：无需针对问题执行任何操作。
    MEDIUM：问题需要处理，但不紧急。
    HIGH：问题必须优先处理。
    FATAL：问题必须立即处理，以防止产生进一步的损害。
  --events.[N].title
    required    string    body    事件标题，最大255字符。
  --events.[N].type.business
    required    string    body    事件所属业务领域标签，可选类别如下： attack – 攻击 vulnerability – 漏洞 compliance check – 合规检查 risk - 风险 public opinion - 舆情 illegal&violation - 违法违规 security bulletin - 公告
  --events.[N].version
    required    string    body    SA数据对象版本号，数据接入时需携带版本号。版本号由SA服务团队负责更新，数据源只可填写SA给定的版本号。目前版本为1.0.0。
  --events.[N].arrive_time
    optional    string    body    数据接收时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区。
     是指事件数据被SA侧接收的时间，由SA接收时填写，产品上报数据时不用填写。
  --events.[N].compliance.checkitem_id
    optional    string    body    检查项（检查规则）编号
  --events.[N].compliance.checkpoint_id
    optional    string    body    检查点（检查结果）编号，检查项对同一个资源的检查结果
  --events.[N].compliance.properties
    optional    string    body    属性信息
  --events.[N].compliance.spec_id
    optional    string    body    检查规范编号，默认选第一个
  --events.[N].compliance.status
    optional    string    body    合规检查结果，取值定义：PASSED、WARNING、FAILED、NOT_AVAILABLE。
    说明：
    PASSED - 接受评估的所有资源都已通过安全检查。
    WARNING - 某些信息缺失或配置不支持此检查。
    FAILED - 至少有一个接受评估的资源未能通过安全检查。
    NOT_AVAILABLE - 由于服务中断或 API 错误，无法执行检查。
  --events.[N].confidence
    optional    integer    body    事件的置信度。置信度的定义旨在说明识别的行为或问题的可能性。
    取值范围：0-100，0表示置信度为0%，100表示置信度为100%。
  --events.[N].criticality
    optional    integer    body    关键性，是指事件涉及的资源的重要性级别。
    取值范围：0-100，0表示资源不关键，100表示最关键资源。
  --events.[N].data_source.domain_id
    optional    string    body    数据源产品所属管理账号的ID，最大36个字符。
  --events.[N].data_source.product_feature
    optional    string    body    产品功能特性名称，用来指明检测到当前事件的产品的功能特性。
  --events.[N].data_source.project_id
    optional    string    body    数据源产品所属项目的ID，最大36个字符。
  --events.[N].data_source.region_id
    optional    string    body    数据源产品所在区域，具体取值范围查看华为云地区和终端节点定义。
  --events.[N].data_source.type
    optional    integer    body    数据源类型，取值范围如下：
    1 - 华为产品
    2 - 第三方产品
    3 - 租户私有产品
  --events.[N].data_source_fields
    optional    object    body    数据源自定义信息，最多支持50个key/value对，约束条件：
    1、该对象不能包含冗余数据，并且不能与已定义的SSA事件格式字段冲突。
    2、字段名称可以包含字母数字字符、空格和以下符号：_ . / = + \ - @。
    示例：
    "data_source_fields": {
        "key1": "value1",
        "key2", "value2",
      }
  --events.[N].environment.project_id
    optional    string    body    租户项目ID，用来标识事件所属项目区域。
  --events.[N].environment.region_id
    optional    string    body    数据源产品所在区域，具体取值范围查看华为云地区和终端节点定义。
  --events.[N].last_observed_time
    optional    string    body    最新发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区。
  --events.[N].malware.name
    optional    string    body    恶意软件名称，最大64个字符。
  --events.[N].malware.path
    optional    string    body    恶意软件在系统中的路径，最大512个字符。
  --events.[N].malware.properties.mod
    optional    string    body    系统权限（例如：777，755）。
  --events.[N].malware.properties.pid
    optional    string    body    进程ID。
  --events.[N].malware.properties.start_time
    optional    string    body    进程启动时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。
  --events.[N].malware.properties.user
    optional    string    body    系统角色（例如:root，service）。
  --events.[N].malware.sha256
    optional    string    body    恶意软件sha256
  --events.[N].malware.state
    optional    string    body    恶意软件状态，取值范围：OBSERVED、REMOVAL_FAILED、REMOVED。
  --events.[N].malware.type
    optional    string    body    恶意软件类型，遵循STIX规范： adware、backdoor、bot、bootkit、ddos、downloader、dropper、exploit-kit、keylogger、ransomware、remote-access-trojan、resource-exploitation、rogue-security-software、rootkit、screen-capture、spyware、trojan、unknown、virus、webshell、wiper、worm
  --events.[N].network.dest_domain
    optional    string    body    目标域名，最大128个字符。
  --events.[N].network.dest_geo.city_code
    optional    string    body    城市编码。
  --events.[N].network.dest_geo.country_code
    optional    string    body    国家简码ISO 3166-1 alpha-2，例如：CN、US、DE、IT、SG。
  --events.[N].network.dest_geo.latitude
    optional    number    body    纬度。
  --events.[N].network.dest_geo.longitude
    optional    number    body    经度。
  --events.[N].network.dest_ip
    optional    string    body    目标IP地址。
  --events.[N].network.dest_port
    optional    integer    body    目标端口，0–65535。
  --events.[N].network.direction
    optional    string    body    方向，取值范围：IN、OUT。
  --events.[N].network.protocol
    optional    string    body    协议。
  --events.[N].network.src_domain
    optional    string    body    源域名，最大128个字符。
  --events.[N].network.src_geo.city_code
    optional    string    body    城市编码。
  --events.[N].network.src_geo.country_code
    optional    string    body    国家简码ISO 3166-1 alpha-2，例如：CN、US、DE、IT、SG。
  --events.[N].network.src_geo.latitude
    optional    number    body    纬度。
  --events.[N].network.src_geo.longitude
    optional    number    body    经度。
  --events.[N].network.src_ip
    optional    string    body    源IP地址。
  --events.[N].network.src_port
    optional    integer    body    源端口，0–65535。
  --events.[N].phase
    optional    string    body    阶段：Prepartion|Detection and Analysis|Containm，Eradication& Recovery| Post-Incident-Activity。
  --events.[N].remediation.recommendation
    optional    string    body    处理建议，最长512个字符。
  --events.[N].remediation.url
    optional    string    body    链接，指向该事件的一般修复信息。该URL必须可以从公网访问，不需要提供凭证。
  --events.[N].resource.ep_id
    optional    string    body    企业项目ID。
  --events.[N].resource.ep_name
    optional    string    body    企业项目名称。
  --events.[N].resource.project_id
    optional    string    body    资源所属项目ID。
  --events.[N].resource.region_id
    optional    string    body    区域。
  --events.[N].resource.tags
    optional    object    body    资源标签
    1、最多50个key/values对。
    2、values：最大255字符。
    3、取值范围：字母数字、空格、“+”、“-”、“=”、“.”、“_”、“:”、“/”、“@”。
  --events.[N].severity.normalize_score
    optional    integer    body    严重性评分取值范围：0-100；
    与严重性等级的对应关系：
    TIPS 0；
    LOW 1-39；
    MEDIUM 40-69；
    HIGH 70-89；
    FATAL 90-100。
  --events.[N].severity.original_score
    optional    integer    body    严重性原始评分，指在数据源产品中的评分。
  --events.[N].sla
    optional    integer    body    约束闭环时间：单位：天。
  --events.[N].source_url
    optional    string    body    事件URL链接，指向数据源产品中有关当前事件说明的页面。
  --events.[N].threat_intel.confidence
    optional    integer    body    置信度，不同来源目前置信度分值定义不一样（分数）。
  --events.[N].threat_intel.description
    optional    string    body    威胁情报描述。
  --events.[N].threat_intel.id
    optional    string    body    情报Id。
  --events.[N].threat_intel.indicator_type
    optional    string    body    威胁情报类型，Domain、Email_Address、Hash_MD5、Hash_SHA1、Hash_SHA256、 Hash_SHA512、IPv4_Address、IPv6_Address、URL。
  --events.[N].threat_intel.information_source
    optional    string    body    威胁情报源，最大64个字符。
  --events.[N].threat_intel.labels
    optional    string    body    标签，如'矿池','外联'等，"Directory Scan|Directory Traversal"。
  --events.[N].threat_intel.modified
    optional    string    body    威胁情报的更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区。
  --events.[N].threat_intel.properties.belongs_to_refs
    optional    string    body    IP AS 自治系统。
  --events.[N].threat_intel.properties.create_time
    optional    string    body    编译时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区。
  --events.[N].threat_intel.properties.display_name
    optional    string    body    显示名称。
  --events.[N].threat_intel.properties.domain_dns_type
    optional    string    body    DNS类别。A|NS|CNAME|TXT。
  --events.[N].threat_intel.properties.domain_family
    optional    string    body    例如：banjori|iodine。
  --events.[N].threat_intel.properties.domain_resolves_to_refs
    optional    string    body    解析的IP地址。
  --events.[N].threat_intel.properties.file_class
    optional    string    body    文件类别，TEXT|XCODE。
  --events.[N].threat_intel.properties.file_family
    optional    string    body    家族，例如：wannacry（勒索软件）。
  --events.[N].threat_intel.properties.file_maltype
    optional    string    body    类别，例如：trojan（特洛伊）。
  --events.[N].threat_intel.properties.file_md5
    optional    string    body    恶意软件Md5。
  --events.[N].threat_intel.properties.file_name
    optional    string    body    文件名称。
  --events.[N].threat_intel.properties.file_sha1
    optional    string    body    恶意软件Sha1。
  --events.[N].threat_intel.properties.file_sha256
    optional    string    body    恶意软件Sha256值。
  --events.[N].threat_intel.properties.ip_location
    optional    string    body    地区 格式：country/provice/city/lngwgs/latwgs。
  --events.[N].threat_intel.properties.ip_resolves_to_refs
    optional    string    body    mac地址。
  --events.[N].threat_intel.properties.url_belongs_to_ref
    optional    string    body    邮箱账户，@之前部分。
  --events.[N].threat_intel.properties.url_host
    optional    string    body    例：3ms.huawei.com。
  --events.[N].threat_intel.properties.url_resolves_to_refs
    optional    string    body    IP地址。
  --events.[N].threat_intel.severity
    optional    integer    body    严重程度，不同渠道定义值不一样（分数）。
  --events.[N].threat_intel.valid_from
    optional    string    body    有效期开始（可读字符串）。
  --events.[N].threat_intel.valid_until
    optional    string    body    有效期结束（可读字符串）。
  --events.[N].type.category
    optional    string    body    类别，推荐使用预定义的类型分类。
  --events.[N].type.classifier
    optional    string    body    分类器，推荐使用预定义的分类器。
    如果指定了分类器，则必须指定类别。
  --events.[N].type.properties.effects
    optional    string    body    影响，适用全部类型
  --events.[N].type.properties.killchain
    optional    string    body    Kill chain事件分类，仅当business为attack有效
  --events.[N].type.properties.ttps
    optional    string    body    Mitre Array 事件分类，仅当business为attack有效
  --events.[N].type.tech_domain
    optional    string    body    技术领域标签：
    OS：主机
    APP：应用
    NET：网络
    OPS：运维
    CS：云服务
    CSP：平台云服务
  --events.[N].verification_state
    optional    string    body    事件验证状态，标识事件的准确性。 Unknown – 未知，默认 True_positive – 确认 False_positive – 误报。
  --events.[N].vulnerability_patch.cve_ids
    optional    string    body    CVE编号列表。
  --events.[N].vulnerability_patch.major_level
    optional    string    body    重要等级。
  --events.[N].vulnerability_patch.patch_id
    optional    string    body    补丁编号。
  --events.[N].vulnerability_patch.patch_name
    optional    string    body    补丁名称。
  --events.[N].vulnerability_patch.reference_url
    optional    string    body    参考链接。
  --events.[N].vulnerability_patch.release_time
    optional    string    body    发布时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息
          为事件发生时区，无法解析时区的时间，默认时区填东八区。
  --events.[N].vulnerability_patch.repair_cmd
    optional    string    body    修复命令。
  --events.[N].vulnerability_patch.repair_necessity
    optional    string    body    修复必要程度（1：需立刻修复，2：可延后修复，3：暂可以不修复）。
  --events.[N].vulnerability_patch.status
    optional    string    body    补丁状态。
  --events.[N].vulnerability_patch.type
    optional    string    body    补丁类型（0：linux，1：windows，2：web-cms）。
  --events.[N].vulnerability_patch.vendor_name
    optional    string    body    漏洞报告提供者信息。
  --events.[N].vulnerability_patch.vulnerable_package
    optional    string    body    受影响软件版本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA ImportEvents/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ImportEvents/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "events": [
      {
        "arrive_time": "2020-10-10T13:10:40.436+0800",
        "compliance": {
          "checkitem_id": "string",
          "checkpoint_id": "string",
          "properties": "string",
          "spec_id": "string",
          "status": "string"
        },
        "confidence": 80,
        "count": 1,
        "create_time": "2020-10-10T13:10:40.436+0800",
        "criticality": 85,
        "data_source": {
          "company_name": "xxx",
          "domain_id": "dfaf9864b95c448797b5dc0f0xxxxxxx",
          "product_feature": "xxx",
          "product_name": "xxx",
          "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
          "region_id": "xx-xx-1",
          "type": 1
        },
        "data_source_fields": {},
        "description": "TCP Malformed",
        "environment": {
          "domain_id": "dfaf9864b95c448797b5dc0f0xxxxxxx",
          "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
          "region_id": "xx-xx-1",
          "type": "xxx"
        },
        "event_id": "1683fbf6-01fd-49f4-8222-0fe33d3f2d2e",
        "first_observed_time": "2020-10-10T13:10:40.436+0800",
        "handle_status": "New",
        "last_observed_time": "2020-10-10T13:10:40.436+0800",
        "malware": {
          "name": "string",
          "path": "string",
          "properties": {
            "mod": "string",
            "pid": "string",
            "start_time": "string",
            "user": "string"
          },
          "sha256": "string",
          "state": "string",
          "type": "string"
        },
        "network": {
          "dest_domain": "string",
          "dest_geo": {
            "city_code": "string",
            "country_code": "string",
            "latitude": 1.352083,
            "longitude": 103.81984
          },
          "dest_ip": "xxx.xxx.xxx.xxx",
          "dest_port": 80,
          "direction": "IN",
          "protocol": "string",
          "src_domain": "string",
          "src_geo": {
            "city_code": "string",
            "country_code": "string",
            "latitude": 1.352083,
            "longitude": 103.81984
          },
          "src_ip": "string",
          "src_port": 0
        },
        "phase": "string",
        "remediation": {
          "recommendation": "string",
          "url": "string"
        },
        "resource": {
          "domain_id": "dfaf9864b95c448797b5dc0f0xxxxxxx",
          "ep_id": "string",
          "ep_name": "string",
          "id": "f1f4076a-9d12-497f-aac4-a9dcb5462fcc",
          "name": "ecs-s3_large_2_win-20200828214727",
          "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
          "provider": "ecs",
          "region_id": "xx-xx-1",
          "tags": {},
          "type": "cloudservers"
        },
        "severity": {
          "label": "MEDIUM",
          "normalize_score": 60,
          "original_score": 6
        },
        "sla": 0,
        "source_url": "https://www.xxx.com",
        "threat_intel": {
          "confidence": 0,
          "description": "string",
          "id": "string",
          "indicator_type": "string",
          "information_source": "string",
          "labels": "string",
          "modified": "string",
          "properties": {
            "belongs_to_refs": "string",
            "create_time": "string",
            "display_name": "string",
            "domain_dns_type": "string",
            "domain_family": "string",
            "domain_resolves_to_refs": "string",
            "file_class": "string",
            "file_family": "string",
            "file_maltype": "string",
            "file_md5": "string",
            "file_name": "string",
            "file_sha1": "string",
            "file_sha256": "string",
            "ip_location": "string",
            "ip_resolves_to_refs": "string",
            "url_belongs_to_ref": "string",
            "url_host": "string",
            "url_resolves_to_refs": "string"
          },
          "severity": 0,
          "valid_from": "string",
          "valid_until": "string"
        },
        "title": "TCP Malformed",
        "type": {
          "business": "attack",
          "category": "Brute Force",
          "classifier": "ssh",
          "properties": {
            "effects": "string",
            "killchain": "string",
            "ttps": "string"
          },
          "tech_domain": "OS"
        },
        "verification_state": "Unknown",
        "version": "1.0.0",
        "vulnerability_patch": {
          "cve_ids": "cve-xx",
          "major_level": "string",
          "patch_id": "string",
          "patch_name": "string",
          "reference_url": "string",
          "release_time": "string",
          "repair_cmd": "string",
          "repair_necessity": "string",
          "status": "string",
          "type": "string",
          "vendor_name": "string",
          "vulnerable_package": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA ImportEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "sa.00000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "sa.00000012",
  "error_msg": "Invalid user token!"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "sa.00000008",
  "error_msg": "System inner error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
