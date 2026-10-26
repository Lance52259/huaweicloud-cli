# ShowStandardSnapshot

查询单个快照信息。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/snapshots/{{snapshot_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    **参数解释**
    快照ID。
    可通过[查询云硬盘快照详情列表](evs_04_2021.xml)接口获取云硬盘快照ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

```bash
hcloud EVS ShowStandardSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot.id
    string    **参数解释**
    云硬盘快照ID。
    **取值范围**
    不涉及。
  snapshot.name
    string    **参数解释**
    云硬盘快照名称。
    名称以autobk_snapshot_为前缀的快照是创建云硬盘备份时系统自动创建的，请不要进行“删除云硬盘快照”和“回滚快照到云硬盘”操作。
    **取值范围**
    不涉及。
  snapshot.description
    string    **参数解释**
    云硬盘快照描述信息。
    **取值范围**
    不涉及。
  snapshot.created_at
    string    **参数解释**
    云硬盘快照创建时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
    **取值范围**
    不涉及。
  snapshot.updated_at
    string    **参数解释**
    云硬盘快照更新时间。
    **取值范围**
    不涉及。
  snapshot.volume_id
    string    **参数解释**
    快照所属的云硬盘ID。
    **取值范围**
    不涉及。
  snapshot.size
    integer    **参数解释**
    云硬盘快照大小，单位为GiB。
    **取值范围**
    不涉及。
  snapshot.status
    string    **参数解释**
    云硬盘快照的状态。
    **取值范围**
    具体请参见[云硬盘快照状态](evs_04_0041.xml)。
  snapshot.project_id
    string    **参数解释**
    项目ID。
    **取值范围**
    不涉及。
  snapshot.enterprise_project_id
    string    **参数解释**
    快照所属的企业项目ID。
    **取值范围**
    不涉及。
  snapshot.encrypted
    boolean    **参数解释**
    是否为加密快照。
    **取值范围**
    不涉及。
  snapshot.cmk_id
    string    **参数解释**
    快照所属的云硬盘ID的密钥ID。
    **取值范围**
    不涉及。
  snapshot.category
    string    **参数解释**
    快照类型。
    **取值范围**
    枚举值：standard/flash。
  snapshot.availability_zone
    string    **参数解释**
    快照所属AZ。
    **取值范围**
    不涉及。
  snapshot.tags.{*}
    string    **参数解释**
    快照所属标签。
    标签的key：String类型，最大长度36个字符。
    由英文字母、数字、下划线、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    **取值范围**
    不涉及。
  snapshot.instant_access
    boolean    **参数解释**
    是否开启了快照极速可用功能。
    **取值范围**
    true：开启。仅SSD系列云盘支持开启该功能。
    false：关闭。即快照为未开启快照极速可用功能的存量快照。
  snapshot.retention_at
    string    **参数解释**
    快照保留的时间。
    **取值范围**
    不涉及。
  snapshot.instant_access_retention_at
    string    **参数解释**
    设置快照极速可用功能的保留时间，保留时间到期后自动关闭快照极速可用功能。
    **取值范围**
    默认与参数retention_at的值一致。
  snapshot.incremental
    boolean    **参数解释**
    是否增量快照。
    **取值范围**
    true，false。
  snapshot.snapshot_type
    string    **参数解释**
    快照创建来源。
    **取值范围**
    auto：自动创建快照。
    user：手动创建快照。
    copy：复制快照。
  snapshot.progress
    string    **参数解释**
    快照创建进度，单位为百分比。
    **取值范围**
    不涉及。
  snapshot.encrypt_algorithm
    string    **参数解释**
    加密快照的加密算法。
    **取值范围**
    不涉及。
  snapshot.snapshot_chains.[N].id
    string    **参数解释**
    快照链ID。
    **取值范围**
    不涉及。
  snapshot.snapshot_chains.[N].availability_zone
    string    **参数解释**
    快照链所属云硬盘的可用区。
    **取值范围**
    不涉及。
  snapshot.snapshot_chains.[N].snapshot_count
    integer    **参数解释**
    快照链上的快照个数。
    **取值范围**
    大于等于0。
  snapshot.snapshot_chains.[N].capacity
    number    **参数解释**
    快照链的大小。
    **取值范围**
    大于等于0。
  snapshot.snapshot_chains.[N].project_id
    string    **参数解释**
    项目ID。
    **取值范围**
    不涉及。
  snapshot.snapshot_chains.[N].volume_id
    string    **参数解释**
    快照链所属的云硬盘ID。
    **取值范围**
    不涉及。
  snapshot.snapshot_chains.[N].category
    string    **参数解释**
    快照链的类型。
    **取值范围**
    当前快照链支持"standard"、"standard_copy"两种类型。
  snapshot.snapshot_chains.[N].created_at
    string    **参数解释**
    创建时间。
    **取值范围**
    不涉及。
  snapshot.snapshot_chains.[N].updated_at
    string    **参数解释**
    更新时间。
    **取值范围**
    不涉及。
  snapshot.snapshot_group_id
    string    **参数解释**
    快照所属的一致性快照组id。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot": {
    "availability_zone": "az2.dc2",
    "category": "flash",
    "created_at": "2023-07-03T08:53:13.373010",
    "encrypted": false,
    "enterprise_project_id": "0",
    "id": "308c213b-5e09-478e-a772-c81b20749fea",
    "instant_access": true,
    "instant_access_retention_at": "2023-07-07T08:53:13.373010",
    "project_id": "7c08fb7726964bf5b70a1f55a4cd6017",
    "retention_at": "2023-07-07T08:53:13.373010",
    "size": 1,
    "status": "available",
    "tags": {},
    "updated_at": "2023-07-03T08:53:13.578010",
    "volume_id": "66016b8d-b850-4afb-b2a4-d5903e9ffb59"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "EVS.XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
