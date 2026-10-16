# ShowColumnInfos

查询对象的列信息（列映射、列过滤）

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/job/{{job_id}}/column-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --object_ids.[N]
    optional    array<string>    body    列所属的对象信息
  --refresh
    optional    boolean    body    是否重新从node获取列信息，默认为否。
```

## 请求示例

1. 执行 `hcloud DRS ShowColumnInfos/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowColumnInfos/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "object_ids": [
      {}
    ],
    "refresh": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ShowColumnInfos/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  column_map_infos.[N].object_id
    string    对象id
  column_map_infos.[N].column_info_lists.[N].column_name
    string    列名
  column_map_infos.[N].column_info_lists.[N].column_type
    string    列类型
  column_map_infos.[N].column_info_lists.[N].key_type
    string    列的键类型。
  column_map_infos.[N].column_info_lists.[N].column_mapped_name
    string    列映射后的名称
  column_map_infos.[N].column_info_lists.[N].status
    boolean    该列是否过滤
  column_map_infos.[N].column_info_lists.[N].partition
    boolean    该列是否partitionKey
  column_map_infos.[N].column_info_lists.[N].desensitization_algorithm
    string    列的脱敏算法类型（主键和唯一键不支持）。取值：
    - NAME ：姓名中间遮盖。
    - PHONE ：电话中间遮盖。
    - IDENTITY_CARD ：证件号码中间遮盖。 
    - BANK_CARD ：银行卡号中间遮盖。
    - EMAIL ：邮箱前缀首字母后遮盖。
    - ADDRESS ：地址后缀遮盖。 
    - DATE ：仅保留年代日期替换为1月1日。 
    - NUMERIC ：数字变0。
    - SECRET_CONTENT ：大段文本全替换。
  object_with_column_infos.[N].id
    string    本节点id
  object_with_column_infos.[N].parent_id
    string    父节点id
  object_with_column_infos.[N].type
    string    节点类型
  object_with_column_infos.[N].name
    string    节点名称
  object_with_column_infos.[N].alias_name
    string    节点别名
  object_with_column_infos.[N].notices.[N]
    array<string>    提示信息，例如提示库下表过多
  object_with_column_infos.[N].extend_info
    string    扩展信息，例如提示有无数据,结构是否在目标库中存在
  object_with_column_infos.[N].is_support_expand
    boolean    是否支持展开查询
  object_with_column_infos.[N].has_column_info
    boolean    是否有列信息
  object_with_column_infos.[N].is_preset
    boolean    是否预置
  object_with_column_infos.[N].token_count
    string    token个数
  object_with_column_infos.[N].is_sent
    boolean    是否已经下发给node
  object_with_column_infos.[N].sent_alias_name
    string    下发给node的别名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "column_map_infos": [
    {
      "column_info_lists": [
        {
          "column_mapped_name": null,
          "column_name": "id",
          "column_type": "int unsigned",
          "key_type": "PRI",
          "partition": false,
          "status": true
        }
      ],
      "object_id": "test-*-*-test2"
    }
  ],
  "object_with_column_infos": []
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
