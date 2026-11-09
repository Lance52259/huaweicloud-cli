# CreateStandardSnapshot

创建标准快照。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/snapshots`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot.description
    optional    string    body    **参数解释**
    云硬盘快照描述。
    **约束限制**
    不涉及。
    **取值范围**
    最大支持85个字符。
    **默认取值**
    不涉及。
  --snapshot.enterprise_project_id
    optional    string    body    **参数解释**
    云硬盘快照的企业项目id。
    
    关于企业项目ID的获取及企业项目特性的详细信息，请参考："[[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)"](tag:hws)[[企业管理用户指南](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/zh-cn_topic_0123692049.html)](tag:hws_hk)。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    0，表示default企业项目。
  --snapshot.incremental
    optional    boolean    body    **参数解释**
    是否创建增量快照。
    **约束限制**
    不涉及。
    **取值范围**
    - true：创建增量快照。
    - false：创建全量快照。
    **默认取值**
    true
  --snapshot.instant_access
    optional    boolean    body    **参数解释**
    是否开启极速可用功能。
    **约束限制**
    不涉及。
    **取值范围**
    - true：表示开启。
    - false：表示不开启。
    **默认取值**
    默认为false，表示不开启。
  --snapshot.name
    optional    string    body    **参数解释**
    云硬盘快照名称。
    可通过[查询云硬盘快照详情列表](evs_04_2021.xml)接口获取云硬盘快照名称。
    **约束限制**
    不涉及。
    **取值范围**
    最大支持64个字符。
    **默认取值**
    不涉及。
  --snapshot.retention_days
    optional    integer    body    **参数解释**
    设置快照的保留时间，单位为天。保留时间到期后快照会被自动释放。
    **约束限制**
    不涉及。
    **取值范围**
    1~65536。
    **默认取值**
    空，表示快照不会被自动释放。
  --snapshot.tags.{*}
    optional    string    body    **参数解释**
    云硬盘快照的标签。
    标签的key：String类型，最大长度36个字符。
    由英文字母、数字、下划线、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot.volume_id
    optional    string    body    **参数解释**
    云硬盘id。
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

执行 `hcloud EVS CreateStandardSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CreateStandardSnapshot --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "snapshot": {
      "description": "string",
      "enterprise_project_id": "string",
      "incremental": true,
      "instant_access": true,
      "name": "string",
      "retention_days": 0,
      "tags": {
        "{*}": "value"
      },
      "volume_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS CreateStandardSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**
    任务ID。
    如果需要查询job的状态，请参考：["[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)"](tag:hws)["[查询job的状态](https://support.huaweicloud.com/intl/zh-cn/api-evs/evs_04_0054.html)"](tag:hws_hk)。      
     **取值范围**
     不涉及。
  snapshot_id
    string    **参数解释**
    快照ID。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "ee62a0c1e79c4e11be5adc17a49f69ef",
  "snapshot_id": "bb02c803-55ac-4e84-9c80-60d352199d7d"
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
