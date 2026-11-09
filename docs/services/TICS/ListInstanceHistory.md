# ListInstanceHistory

查询作业的历史实例列表

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/job-instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
  --job_id
    optional    string    query    任务id，最大32位，字母和数字组成
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud TICS ListInstanceHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TICS ListInstanceHistory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "league_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud TICS ListInstanceHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].end_time
    string    结束时间
  lists.[N].ext
    string    参数等额外信息
  lists.[N].id
    string    实例id
  lists.[N].is_single_predict
    boolean    单方还是双方预测
  lists.[N].job_instance_type
    string    作业类型，HFL.横向联邦，SQL.联邦分析，VFL_EVALUATE.联邦评估，VFL_FEATURE_SELECTION.特征选择，VFL_ID_TRUNCATION.Id截断，VFL_PREDICT.联邦预测，VFL_SAMPLE_ALIGNMENT.样本对齐，VFL_TRAIN.联邦训练
  lists.[N].job_name
    string    作业名称
  lists.[N].job_partner
    string    参与方信息
  lists.[N].result_ext
    string    参数等额外信息
  lists.[N].round_id
    integer    作业执行总轮数
  lists.[N].start_time
    string    开始时间
  lists.[N].status
    string    作业、任务状态，作业任务状态，NEW.新建,SUBMITING.提交中,ACCEPTED.已接收,DEPLOYING.部署中,RUNNING.运行中,SUCCEEDED.成功,FAILED.失败,TERMINATED.中止,TERMINATING.中止中,PENDING.等待中
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "end_time": "2022-10-28T03:34:35.000+00:00",
      "id": "f9533bfefca7467e88feca4f592c3b04",
      "job_instance_type": "SQL",
      "job_name": "F3jDA",
      "result_ext": "1",
      "round_id": 1,
      "start_time": "2022-10-28T03:34:28.000+00:00",
      "status": "SUCCEEDED"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
