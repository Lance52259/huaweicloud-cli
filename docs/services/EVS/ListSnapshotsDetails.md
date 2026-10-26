# ListSnapshotsDetails

查询快照详情列表。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/snapshots/detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    **参数解释**
    快照对应的云硬盘所在的可用区。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释**
    快照的企业项目ID。
    
    关于企业项目ID的获取及企业项目特性的详细信息，请参考："[[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)](tag:hws)[[企业管理用户指南](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/zh-cn_topic_0123692049.html)](tag:hws_hk)"。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --id
    optional    string    query    **参数解释**
    快照ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --ids
    optional    string    query    **参数解释**
    快照id列表，多个id直接用,号隔开，格式为ids=id1,id2,...,idx。返回有效id对应的快照信息，无效的id会被忽略。
    **约束限制**
    最多支持一次查询60个id。 如果“id”和“ids”查询参数同时存在，“id”会被忽略。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --limit
    optional    string    query    **参数解释**
    返回结果个数限制。
    
    当租户所有的快照数量大于50个时，为了提升您的查询效率，建议查询的时候使用limit参数，并且参数值最大设置为50。查询示例：
    
    GET /v2/xxx/snapshots/detail?limit=50，表示查询第1~50个快照。GET /v2/xxx/snapshots/detail?offset=50&limit=50，表示查询第51~100个快照。
    **约束限制**
    不涉及。
    **取值范围**
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
    **默认取值**
    不涉及。
  --marker
    optional    string    query    **参数解释**
    分页查询的起始资源id，取值为上一页最后一条查询记录的资源id。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --name
    optional    string    query    **参数解释**
    快照名称。
    **约束限制**
    不涉及。
    **取值范围**
    最大支持255个字符。
    **默认取值**
    不涉及。
  --offset
    optional    string    query    **参数解释**
    偏移量。
    
    分页查询快照时使用，与limit配合使用。假如共有30个快照，
    设置offset为11，limit为10，即为从第12个快照开始查询，
    一次最多可读取10个快照。
    **约束限制**
    与limit配合使用。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_chain_id
    optional    string    query    **参数解释**
    快照链ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_group_id
    optional    string    query    **参数解释**
    快照一致性组ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_type
    optional    string    query    **参数解释**
    快照来源。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --sort_dir
    optional    string    query    **参数解释**
    返回结果按照降序或升序排列，默认为“desc”。 
    **约束限制**
    不涉及。
    **取值范围**
    - desc：降序。
    - asc：升序。
    **默认取值**
    desc
  --sort_key
    optional    string    query    **参数解释**
    返回结果按该关键字排序。
    **约束限制**
    不涉及。
    **取值范围**
    - id：云硬盘快照ID。
    - status：云硬盘快照状态，取值可参考："[云硬盘快照状态。](evs_04_0041.xml)"。
    - size：云硬盘快照大小，单位为GiB。
    - created_at：云硬盘快照创建时间。
    **默认取值**
    created_at
  --status
    optional    string    query    **参数解释**
    快照状态。
    **约束限制**
    不涉及。
    **取值范围**
    [具体请参见[云硬盘快照状态](evs_04_0041.xml)。]
    **默认取值**
    不涉及。
  --tag_key
    optional    string    query    **参数解释**
    快照标签的key。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --tags
    optional    string    query    **参数解释**
    快照标签的key/value对，例如[{"key":"bbb","value":"bbb"}]。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --volume_id
    optional    string    query    **参数解释**
    快照对应的云硬盘ID。
    可通过[查询所有云硬盘详情](evs_04_2006.xml)获取云硬盘ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EVS ListSnapshotsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListSnapshotsDetails --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "ids": "value",
    "limit": "value",
    "marker": "value",
    "name": "value",
    "offset": "value",
    "snapshot_chain_id": "value",
    "snapshot_group_id": "value",
    "snapshot_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tag_key": "value",
    "tags": "value",
    "volume_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS ListSnapshotsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshots.[N].id
    string    **参数解释**
    云硬盘快照ID。
    **取值范围**
    不涉及。
  snapshots.[N].name
    string    **参数解释**
    云硬盘快照名称。
    名称以autobk_snapshot_为前缀的快照是创建云硬盘备份时系统自动创建的，请不要进行“删除云硬盘快照”和“回滚快照到云硬盘”操作。
    **取值范围**
    不涉及。
  snapshots.[N].description
    string    **参数解释**
    云硬盘快照描述信息。
    **取值范围**
    不涉及。
  snapshots.[N].created_at
    string    **参数解释**
    云硬盘快照创建时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
    **取值范围**
    不涉及。
  snapshots.[N].updated_at
    string    **参数解释**
    云硬盘快照更新时间。
    **取值范围**
    不涉及。
  snapshots.[N].volume_id
    string    **参数解释**
    快照所属的云硬盘ID。
    **取值范围**
    不涉及。
  snapshots.[N].size
    integer    **参数解释**
    云硬盘快照大小，单位为GiB。
    **取值范围**
    不涉及。
  snapshots.[N].status
    string    **参数解释**
    云硬盘快照的状态。
    **取值范围**
    具体请参见[云硬盘快照状态](evs_04_0041.xml)。
  snapshots.[N].project_id
    string    **参数解释**
    项目ID。
    **取值范围**
    不涉及。
  snapshots.[N].enterprise_project_id
    string    **参数解释**
    快照所属的企业项目ID。
    **取值范围**
    不涉及。
  snapshots.[N].encrypted
    boolean    **参数解释**
    是否为加密快照。
    **取值范围**
    不涉及。
  snapshots.[N].cmk_id
    string    **参数解释**
    快照所属的云硬盘ID的密钥ID。
    **取值范围**
    不涉及。
  snapshots.[N].category
    string    **参数解释**
    快照类型。
    **取值范围**
    枚举值：standard/flash。
  snapshots.[N].availability_zone
    string    **参数解释**
    快照所属AZ。
    **取值范围**
    不涉及。
  snapshots.[N].tags.{*}
    string    **参数解释**
    快照所属标签。
    标签的key：String类型，最大长度36个字符。
    由英文字母、数字、下划线、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    **取值范围**
    不涉及。
  snapshots.[N].instant_access
    boolean    **参数解释**
    是否开启了快照极速可用功能。
    **取值范围**
    true：开启。仅SSD系列云盘支持开启该功能。
    false：关闭。即快照为未开启快照极速可用功能的存量快照。
  snapshots.[N].retention_at
    string    **参数解释**
    快照保留的时间。
    **取值范围**
    不涉及。
  snapshots.[N].instant_access_retention_at
    string    **参数解释**
    设置快照极速可用功能的保留时间，保留时间到期后自动关闭快照极速可用功能。
    **取值范围**
    默认与参数retention_at的值一致。
  snapshots.[N].incremental
    boolean    **参数解释**
    是否增量快照。
    **取值范围**
    true，false。
  snapshots.[N].snapshot_type
    string    **参数解释**
    快照创建来源。
    **取值范围**
    auto：自动创建快照。
    user：手动创建快照。
    copy：复制快照。
  snapshots.[N].progress
    string    **参数解释**
    快照创建进度，单位为百分比。
    **取值范围**
    不涉及。
  snapshots.[N].encrypt_algorithm
    string    **参数解释**
    加密快照的加密算法。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_chains.[N].id
    string    **参数解释**
    快照链ID。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_chains.[N].availability_zone
    string    **参数解释**
    快照链所属云硬盘的可用区。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_chains.[N].snapshot_count
    integer    **参数解释**
    快照链上的快照个数。
    **取值范围**
    大于等于0。
  snapshots.[N].snapshot_chains.[N].capacity
    number    **参数解释**
    快照链的大小。
    **取值范围**
    大于等于0。
  snapshots.[N].snapshot_chains.[N].project_id
    string    **参数解释**
    项目ID。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_chains.[N].volume_id
    string    **参数解释**
    快照链所属的云硬盘ID。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_chains.[N].category
    string    **参数解释**
    快照链的类型。
    **取值范围**
    当前快照链支持"standard"、"standard_copy"两种类型。
  snapshots.[N].snapshot_chains.[N].created_at
    string    **参数解释**
    创建时间。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_chains.[N].updated_at
    string    **参数解释**
    更新时间。
    **取值范围**
    不涉及。
  snapshots.[N].snapshot_group_id
    string    **参数解释**
    快照所属的一致性快照组id。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"  {\n  \"snapshots\": [\n    {\n      \"status\": \"available\",\n      \"description\": null,\n      \"created_at\": \"2013-06-19T07:15:29.000000\",\n      \"volume_id\": \"ae11e59c-bd56-434a-a00c-04757e1c066d\",\n      \"size\": 5,\n      \"id\": \"6cd26877-3ca3-4f4e-ae2a-38cc3d6183fa\",\n      \"name\": \"name_xx2-snap\",\n      \"updated_at\": null,\n\t  \"category\": \"flash\",\n\t  \"enterprise_project_id\": \"0\",\n\t  \"encrypted\": false,\n\t  \"availability_zone\": \"az1.dc1\",\n\t  \"tags\": {}\n    },\n    {\n      \"status\": \"available\",\n      \"description\": null,\n      \"created_at\": \"2013-06-19T09:08:08.000000\",\n     \"volume_id\": \"ae11e59c-bd56-434a-a00c-04757e1c066d\",\n      \"size\": 5,\n      \"id\": \"b3253e26-5c37-48dd-8bf2-8795dd1e848f\",\n      \"name\": \"name_xx2-snap\",\n      \"updated_at\": null,\n\t  \"category\": \"flash\",\n\t  \"enterprise_project_id\": \"0\",\n\t  \"encrypted\": false,\n\t  \"availability_zone\": \"az1.dc1\",\n\t  \"tags\": {}\n    }\n  ]\n}"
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
