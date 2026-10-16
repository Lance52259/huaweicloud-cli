# ShowFileStatistic

获取服务器文件统计信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/files/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
```

## 请求示例

```bash
hcloud HSS ShowFileStatistic --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_num
    integer    服务器总数
  change_total_num
    integer    总变更数
  change_file_num
    integer    变更文件数
  change_registry_num
    integer    变更注册表数量
  modify_num
    integer    修改数量
  add_num
    integer    新增数量
  delete_num
    integer    删除数量
  trust_num
    integer    trust num
  untrust_num
    integer    untrust num
  unknown_num
    integer    unknown_num
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "add_num": 1,
  "change_file_num": 3,
  "change_registry_num": 0,
  "change_total_num": 3,
  "delete_num": 0,
  "host_num": 2,
  "modify_num": 2,
  "trust_num": 2,
  "unknown_num": 2,
  "untrust_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
