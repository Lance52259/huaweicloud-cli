# ListFileHostEventDetails

某个服务器变更文件信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/{{host_id}}/files/change-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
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
  --change_category
    optional    string    query    变更类别，包含如下:
      - "all" : 全部
      - "modify" : 修改
      - "add" : 新增
      - "delete" : 删除
  --change_type
    optional    string    query    变更类型，包含如下:
      - "all" : 全部
      - "registry" : 注册表
      - "file" : 文件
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
  --file_name
    optional    string    query    文件名称
  --file_path
    optional    string    query    文件路径
  --status
    optional    string    query    状态，包含如下:
      - "all" : 全部
      - "trust" : 可信
      - "untrust" : 不可信
      - "unknown" : 未知
```

## 请求示例

1. 执行 `hcloud HSS ListFileHostEventDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListFileHostEventDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "change_category": "value",
    "change_type": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "file_name": "value",
    "file_path": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud HSS ListFileHostEventDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    文件总条数
  change_total_num
    integer    变更总数
  change_file_num
    integer    变更文件数量
  change_registry_num
    integer    变更注册表数量
  host_name
    string    服务器名称
  data_list.[N].id
    integer    id
  data_list.[N].file_name
    string    文件名称
  data_list.[N].file_path
    string    文件路径
  data_list.[N].status
    string    文件可信状态
  data_list.[N].change_type
    string    变更类型
  data_list.[N].change_category
    string    变更类别
  data_list.[N].after_change
    string    modified hash
  data_list.[N].before_change
    string    hash
  data_list.[N].latest_time
    integer    最后变更时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "change_file_num": 1,
  "change_registry_num": 0,
  "change_total_num": 1,
  "data_list": [
    {
      "after_change": "52e747bc57b35af3433d39bc1b94b94bb5799e6308add37ab76a067c164f7899",
      "before_change": "633f033d3a79bf19fcdb22e2928719ec88dcce3f0352acb1a141a9b68d65c444",
      "change_category": "modify",
      "change_type": "file",
      "file_name": "ls",
      "file_path": "/usr/bin/ls",
      "id": 1047308,
      "latest_time": 1753097419159,
      "status": "trust"
    }
  ],
  "host_name": "test-50050369",
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
