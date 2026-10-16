# ShowGaussMySqlQuotas

获取指定企业项目的资源配额。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --enterprise_project_name
    optional    string    query    企业项目名称。
  --limit
    optional    string    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    取值范围：0 - 10000
```

## 请求示例

1. 执行 `hcloud GaussDB ShowGaussMySqlQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ShowGaussMySqlQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota_list.[N].enterprise_project_id
    string    企业项目ID。
  quota_list.[N].enterprise_project_name
    string    企业项目名称。
  quota_list.[N].instance_quota
    integer    实例个数配额。
  quota_list.[N].vcpus_quota
    integer    CPU核数配额。
  quota_list.[N].ram_quota
    integer    内存使用配额，单位为GB。
  quota_list.[N].availability_instance_quota
    integer    实例剩余配额。
  quota_list.[N].availability_vcpus_quota
    integer    CPU核数剩余配额。
  quota_list.[N].availability_ram_quota
    integer    内存剩余配额。
  total_count
    integer    配额记录的条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota_list": [
    {
      "availability_instance_quota": 1,
      "availability_ram_quota": 8,
      "availability_vcpus_quota": 4,
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "instance_quota": 20,
      "ram_quota": 40,
      "vcpus_quota": 20
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
