# ShowDataProfile

查询概要

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/asset/profile`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --database_name
    required    string    query    数据库名称
  --db_type
    required    string    query    数据库类型
  --dw_id
    required    string    query    数据连接ID
  --table_name
    required    string    query    表名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ShowDataProfile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowDataProfile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "db_type": "value",
    "dw_id": "value",
    "table_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ShowDataProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.db_type
    string    数据库类型
  data.cancel
    boolean    是否取消
  data.table_size
    number    表大小
  data.database_name
    string    数据库名
  data.obs_common_config
    string    obs公共配置
  data.total_row_count
    string    总行数
  data.fields_name.[N]
    array<string>    文件列表
  data.table_name
    string    表名
  data.sample
    string    样本
  data.update_date
    string    修改时间
  data.row_count
    number    采样行数
  data.column_count
    number    列数
  data.unique
    boolean    是否唯一
  data.auto_stop
    boolean    自动停止
  data.time_profile
    boolean    时间档案
  data.queue
    string    duilie
  data.dw_id
    string    连接id
  data.colunms_metric
    object    列概要信息
  data.columns_list.[N].column_name
    string    列名称
  data.columns_list.[N].description
    string    描述
  data.columns_list.[N].type
    string    类型
  rowkey
    string    行键
  status
    string    状态
```

## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
