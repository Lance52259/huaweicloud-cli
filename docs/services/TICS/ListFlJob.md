# ListFlJob

查询联邦学习作业列表

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/fl-jobs`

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
```

## 请求示例

```bash
hcloud TICS ListFlJob --cli-profile=profileName --project_id=value --league_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].algorithm_type
    string    纵向联邦算法类型枚举，XG_BOOST.XGBoost,LIGHT_BGM.LightGBM,LOGISTIC_REGRESSION.逻辑回归,NEURAL_NETWORK.神经网络，FIBINET.FIBINET
  lists.[N].approval_status
    string    fl作业审批状态，APPROVED.审批通过，APPROVING.审批中，NEW.新建，REJECTED.驳回，REVOKED.撤销
  lists.[N].create_time
    string    创建时间
  lists.[N].creator_name
    string    创建人名称
  lists.[N].description
    string    作业描述
  lists.[N].ext
    string    参数等额外信息
  lists.[N].hfl_platform_type
    string    联邦学习运行平台枚举值，LOCAL.本地
  lists.[N].hfl_type
    string    fl作业类型枚举,TRAIN.训练,EVALUATE.评估
  lists.[N].is_single_predict
    boolean    单方还是双方预测
  lists.[N].job_id
    string    作业id
  lists.[N].job_name
    string    作业名称
  lists.[N].job_type
    string    作业类型,SQL.联合SQL分析,HFL.横向联邦学习,VFL.纵向联邦学习,PREDICT.预测，DATA_EXCHANGE.数据交换
  lists.[N].learning_task_type
    string    纵向联邦任务类型,CLASSIFICATION.分类，REGRESSION.拟合
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "algorithm_type": "FIBINET",
      "create_time": "2022-10-26T09:04:50.000+00:00",
      "creator_name": "zhangsan",
      "hfl_platform_type": "LOCAL",
      "hfl_type": "TRAIN",
      "job_id": "25e5a949eb1c44528b2881448a1db5aa",
      "job_name": "ss",
      "job_type": "VFL"
    },
    {
      "algorithm_type": "LOGISTIC_REGRESSION",
      "create_time": "2022-10-19T06:45:37.000+00:00",
      "creator_name": "zhangsan",
      "description": "cc",
      "hfl_platform_type": "LOCAL",
      "hfl_type": "TRAIN",
      "job_id": "1aec7ad4ee834e3c9f08adefb7ab2fe8",
      "job_name": "featuretest",
      "job_type": "VFL"
    }
  ],
  "total": 2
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
