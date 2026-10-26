# ListBiactiveInstanceCandidates

查询实例在目标Region可搭建双活关系的候选实例列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/biactive-instance-candidates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --target_region_code
    required    string    query    **参数解释：**
    目标Region的编码。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data_sync_mode
    optional    string    query    **参数解释：**
    数据同步模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TABLE：表级数据同步模式。
    **默认取值：**
    不传该参数时表示实例级数据同步模式。
  --limit
    optional    integer    query    **参数解释：**
    查询实例个数上限值。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
    **默认取值：**
    不传该参数时，默认查询前100条实例信息。
  --offset
    optional    integer    query    **参数解释：**
    索引位置偏移量，表示从最新一条记录开始偏移offset条数据后查询。
    **约束限制：**
    取值大于或等于0。
    **取值范围：**
    不涉及。
    **默认取值：**
    不传该参数时，查询偏移量默认为0。
  --target_instance_name
    optional    string    query    **参数解释：**
    按目标实例名称过滤。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL ListBiactiveInstanceCandidates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListBiactiveInstanceCandidates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "data_sync_mode": "value",
    "limit": 1,
    "offset": 1,
    "target_instance_name": "value",
    "target_region_code": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL ListBiactiveInstanceCandidates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  instances.[N].id
    string    **参数解释：**
    实例ID。
    **取值范围：**
    不涉及。
  instances.[N].name
    string    **参数解释：**
    实例名称。
    **取值范围：**
    不涉及。
  instances.[N].status
    string    **参数解释：**
    实例状态。
    **取值范围：**
    不涉及。
  instances.[N].actions.[N]
    array<string>    **参数解释：**
    实例当前支持的操作。
    **取值范围：**
    不涉及。
  instances.[N].project_id
    string    **参数解释：**
    项目ID。
    **取值范围：**
    不涉及。
  instances.[N].project_name
    string    **参数解释：**
    项目名称。
    **取值范围：**
    不涉及。
  instances.[N].region_code
    string    **参数解释：**
    区域。
    **取值范围：**
    不涉及。
  instances.[N].node_num
    integer    **参数解释：**
    节点数量。
    **取值范围：**
    不涉及。
  instances.[N].vcpus
    string    **参数解释：**
    vCPU数量。
    **取值范围：**
    不涉及。
  instances.[N].ram
    string    **参数解释：**
    内存大小，单位GB。
    **取值范围：**
    不涉及。
  instances.[N].disk_size
    string    **参数解释：**
    磁盘大小，单位GB。
    **取值范围：**
    不涉及。
  instances.[N].used_disk_size
    string    **参数解释：**
    已使用磁盘大小，单位GB。
    **取值范围：**
    不涉及。
  instances.[N].cidr
    string    **参数解释：**
    VPC CIDR。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "actions": [
        "RESTART"
      ],
      "cidr": "192.168.0.0/24",
      "disk_size": "100",
      "id": "f90458c41aea4c26a9dcbb5740f2ff76in12",
      "name": "geminidb-test",
      "node_num": 3,
      "project_id": "619d3e78f61b4be68bc5aa0b59edcf7b",
      "project_name": "nosql",
      "ram": "8192",
      "region_code": "cn-north-4",
      "status": "normal",
      "used_disk_size": "45",
      "vcpus": "2"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
