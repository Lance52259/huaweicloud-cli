# ShowMessageDiagnosisReport

查询诊断报告详情

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --report_id
    required    string    path    消息积压诊断报告ID
```

## 请求示例

```bash
hcloud Kafka ShowMessageDiagnosisReport --cli-profile=profileName --project_id=value --instance_id=value --report_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  abnormal_item_num
    integer    诊断异常的诊断项总和
  failed_item_num
    integer    诊断失败的诊断项总和
  normal_item_num
    integer    诊断正常的诊断项总和
  diagnosis_dimension_list.[N].name
    string    诊断维度名称
  diagnosis_dimension_list.[N].abnormal_num
    integer    该诊断维度下，异常的诊断项总数
  diagnosis_dimension_list.[N].failed_num
    integer    该诊断维度下，诊断失败的诊断项总和
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].name
    string    诊断项名称
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].result
    string    诊断结果
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].id
    integer    诊断结论ID
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].params.{*}
    string    诊断结论参数列表
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].id
    integer    诊断结论ID
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].params.{*}
    string    诊断结论参数列表
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].partitions.[N]
    array<integer>    诊断异常受影响的分区列表
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].failed_partitions.[N]
    array<integer>    诊断失败的分区列表
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].broker_ids.[N]
    array<integer>    诊断异常受影响的broker列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "abnormal_item_num": 2,
  "diagnosis_dimension_list": [
    {
      "abnormal_num": 1,
      "diagnosis_item_list": [
        {
          "advice_ids": [
            {
              "id": 1,
              "params": {}
            }
          ],
          "broker_ids": [
            1,
            2,
            3
          ],
          "cause_ids": [
            {
              "id": 1,
              "params": {
                "ERROR_CODE": "[1,2,3]",
                "THRESHOLD": "90"
              }
            }
          ],
          "failed_partitions": [
            4,
            5,
            6
          ],
          "name": "fetch_error",
          "partitions": [
            1,
            2,
            3
          ],
          "result": "abnormal"
        }
      ],
      "failed_num": 1,
      "name": "server"
    }
  ],
  "failed_item_num": 2,
  "normal_item_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
