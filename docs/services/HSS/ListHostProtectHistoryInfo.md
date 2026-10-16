# ListHostProtectHistoryInfo

查询静态网页防篡改防护事件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/static/protect-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --end_time
    required    integer    query    **参数解释**:
    查询终止时间，单位毫秒，不可早于start_time，且与start_time相差不可超过30天，否则按照start_time的1天后计算。
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-4070880000000
    **默认取值**:
    不涉及
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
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
    默认为0
  --start_time
    required    integer    query    **参数解释**:
    查询起始时间，单位毫秒，不可早于30天前，如早于30天前，则按照30天前计算。
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-4070880000000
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
  --file_operation
    optional    string    query    **参数解释**:
    事件描述，即文件操作类型
    **约束限制**:
    不涉及
    **取值范围**:
    - add: 新增文件。
    - delete: 删除文件。
    - modify: 修改文件内容。
    - attribute: 修改文件属性。
    
    **默认取值**:
    不涉及
  --file_path
    optional    string    query    **参数解释**:
    防护文件的文件路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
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

1. 执行 `hcloud HSS ListHostProtectHistoryInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostProtectHistoryInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "file_operation": "value",
    "file_path": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud HSS ListHostProtectHistoryInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].occr_time
    integer    **参数解释**:
    检测时间，单位毫秒。（已废弃，请使用occur_time）
    **取值范围**:
    最小值0，最大值4070880000000
  data_list.[N].occur_time
    integer    **参数解释**:
    检测时间，单位毫秒。
    **取值范围**:
    最小值0，最大值4070880000000
  data_list.[N].file_path
    string    **参数解释**：
    防护文件路径
    **取值范围**：
    字符长度0-2000位
  data_list.[N].file_operation
    string    **参数解释**:
    事件描述，即文件操作类型
    **取值范围**:
    - add: 新增文件。
    - delete: 删除文件。
    - modify: 修改文件内容。
    - attribute: 修改文件属性。
    - unknown: 未知。
  data_list.[N].host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度0-64位
  data_list.[N].process_id
    integer    **参数解释**:
    进程ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_name
    string    **参数解释**:
    进程名称
    **取值范围**:
    字符长度0-200位
  data_list.[N].process_cmd
    string    **参数解释**:
    进程命令行
    **取值范围**:
    字符长度0-8192位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "file_operation": "add",
      "file_path": "/root/test/tamper/test.xml",
      "host_ip": "192.168.5.98",
      "host_name": "hss-test",
      "occur_time": 1735660800000,
      "process_cmd": "del test.xml",
      "process_id": 18672,
      "process_name": "program1"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
