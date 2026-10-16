# ModifyColumnInfos

修改对象的列信息（列映射、列过滤）

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/job/{{job_id}}/column-info-modification`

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
  --column_map_infos.[N].column_info_lists.[N].column_mapped_name
    optional    string    body    列映射后的名称
  --column_map_infos.[N].column_info_lists.[N].column_name
    optional    string    body    列名
  --column_map_infos.[N].column_info_lists.[N].column_type
    optional    string    body    列类型
  --column_map_infos.[N].column_info_lists.[N].desensitization_algorithm
    optional    string    body    列的脱敏算法类型（主键和唯一键不支持）。取值：
    - NAME ：姓名中间遮盖。
    - PHONE ：电话中间遮盖。
    - IDENTITY_CARD ：证件号码中间遮盖。 
    - BANK_CARD ：银行卡号中间遮盖。
    - EMAIL ：邮箱前缀首字母后遮盖。
    - ADDRESS ：地址后缀遮盖。 
    - DATE ：仅保留年代日期替换为1月1日。 
    - NUMERIC ：数字变0。
    - SECRET_CONTENT ：大段文本全替换。
  --column_map_infos.[N].column_info_lists.[N].key_type
    optional    string    body    列的键类型。
  --column_map_infos.[N].column_info_lists.[N].partition
    optional    boolean    body    该列是否partitionKey
  --column_map_infos.[N].column_info_lists.[N].status
    optional    boolean    body    该列是否过滤
  --column_map_infos.[N].object_id
    optional    string    body    对象id
```

## 请求示例

1. 执行 `hcloud DRS ModifyColumnInfos/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ModifyColumnInfos/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "column_map_infos": [
      {
        "column_info_lists": [
          {
            "column_mapped_name": "value",
            "column_name": "value",
            "column_type": "value",
            "desensitization_algorithm": "value",
            "key_type": "value",
            "partition": true,
            "status": true
          }
        ],
        "object_id": "value"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ModifyColumnInfos/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  modify_result
    boolean    修改结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "modify_result": true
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
