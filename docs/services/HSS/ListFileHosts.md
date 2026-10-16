# ListFileHosts

云服务器变更列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/files/change-host`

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
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --begin_time
    optional    integer    query    **参数解释**:
    开始时间，13位时间戳
    **约束限制**:
    需小于等于end_time，未传end_time时默认查询至当前时间
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
    **默认取值**:
    不涉及
  --end_time
    optional    integer    query    **参数解释**:
    结束时间，13位时间戳
    **约束限制**:
    需大于等于begin_time，未传begin_time时默认从时间戳0开始查询
    **取值范围**:
    最小值0，最大值9223372036854775807（UTC时区，从1970-01-01 00:00:00开始计算）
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
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListFileHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListFileHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListFileHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    变更云服务器数量
    **取值范围**：
    最小值0，最大值2147483647，单位：台
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].change_total_num
    integer    **参数解释**：
    文件变更与注册表变更总数量
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].change_file_num
    integer    **参数解释**：
    文件变更总数量
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].change_registry_num
    integer    **参数解释**：
    注册表变更总数量
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].latest_time
    integer    **参数解释**：
    最后一次文件/注册表变更时间
    **取值范围**：
    非负长整数，时间格式：13位毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "change_file_num": 2147483647,
      "change_registry_num": 2147483647,
      "change_total_num": 2147483647,
      "host_id": "string",
      "host_name": "string",
      "latest_time": 1609430400000
    }
  ],
  "total_num": 2147483647
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
