# ListLeagueDatasets

功能描述：用户可以使用该接口查询联盟已注册数据集列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/datasets`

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
  --dataset_name
    optional    string    query    数据集名称
  --partner_name
    optional    string    query    partner_name
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud TICS ListLeagueDatasets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TICS ListLeagueDatasets --skeleton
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
    "dataset_name": "value",
    "limit": 1,
    "offset": 1,
    "partner_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud TICS ListLeagueDatasets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].column_list.[N].column_name
    string    字段名称
  lists.[N].column_list.[N].comments
    string    备注信息
  lists.[N].column_list.[N].data_id
    string    数据集id
  lists.[N].column_list.[N].data_type
    string    字段类型
  lists.[N].column_list.[N].fl_label_type
    string    学习数据集标签类型，UNIQUE_ID.唯一标识,FEATURE.特征,LABEL.标签,FILTER.过滤字段
  lists.[N].column_list.[N].is_discrete
    boolean    是否离散
  lists.[N].column_list.[N].length
    integer    长度
  lists.[N].column_list.[N].privacy_policy
    string    隐私策略，HASH.哈希处理，MASK.掩码，NONE.不处理
  lists.[N].column_list.[N].privacy_policy_ext
    string    隐私策略描述
  lists.[N].column_list.[N].sacle
    integer    精度
  lists.[N].column_list.[N].sql_col_privacy_type
    string    分析数据集字段隐私类别，NON_SENSITIVE.非敏感，SENSITIVE.敏感，UNIQUE_ID.唯一主键
  lists.[N].create_time
    string    创建时间
  lists.[N].data_type
    string    数据类型，DWS.DWS类型数据集，LOCAL_CSV.本地文件类型数集据，MRS.HIVE类型数据集，MYSQL.MySql类型数据集，ORACLE.Oracle类型数据集，RDS.RDS类型数据集
  lists.[N].description
    string    描述
  lists.[N].id
    string    数据集id
  lists.[N].name
    string    数据集名称
  lists.[N].partner_domain_name
    string    参与方租户名称
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "columnList": [
        {
          "column_name": "id",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "STRING",
          "fl_label_type": "UNIQUE_ID"
        },
        {
          "column_name": "0",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "FLOAT",
          "feature_type": "CONTINUOUS",
          "fl_label_type": "FEATURE"
        },
        {
          "column_name": "1",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "FLOAT",
          "feature_type": "DISCRETE",
          "fl_label_type": "FEATURE"
        },
        {
          "column_name": "2",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "FLOAT",
          "fl_label_type": "LABEL"
        }
      ],
      "create_time": "2022-11-14T09:08:35.000+00:00",
      "data_type": "LOCAL_CSV",
      "description": "",
      "id": "22a1537969d442a8a29f6148cd3c9b9b",
      "name": "ccc",
      "partner_domain_name": "user2"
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
### 错误响应示例（HTTP 403）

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
