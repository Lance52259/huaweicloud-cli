# ListEpsQuotas

查询企业项目配额组信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-projects/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言, 默认值为en-us。
  --enterprise_project_id
    optional    string    query    企业项目ID。
    - 对于未开通企业多项目服务的用户，不传该参数。
    - 对于已开通企业多项目服务的用户，不传该参数时，表示为default企业项目。
  --enterprise_project_name
    optional    string    query    企业项目名称。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListEpsQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListEpsQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "enterprise_project_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListEpsQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eps_quotas.[N].enterprise_project_id
    string    企业项目ID。
  eps_quotas.[N].enterprise_project_name
    string    企业项目名称。
  eps_quotas.[N].instance_eps_quota
    integer    EPS实例资源配额数量，值为-1时表示配额无限制。
  eps_quotas.[N].vcpus_eps_quota
    integer    EPS计算资源配额数量，值为-1时表示配额无限制。
  eps_quotas.[N].ram_eps_quota
    integer    EPS内存资源配额量，单位为GB，值为-1时表示配额无限制。
  eps_quotas.[N].volume_eps_quota
    integer    EPS磁盘资源配额量，单位为GB，值为-1时表示配额无限制。
  eps_quotas.[N].instance_used
    integer    EPS实例使用数量。
  eps_quotas.[N].vcpus_used
    integer    EPS计算资源使用数量。
  eps_quotas.[N].ram_used
    integer    EPS内存使用配额量，单位为GB。
  eps_quotas.[N].volume_used
    integer    EPS磁盘使用配额量，单位为GB。
  total_count
    integer    配额组数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eps_quotas": [
    {
      "enterprise_project_id": "2c049d98-3347-494f-8767-99af6b3aa5f0",
      "enterprise_project_name": "default",
      "instance_eps_quota": 100,
      "instance_used": 33,
      "ram_eps_quota": 20000,
      "ram_used": 19680,
      "vcpus_eps_quota": 1500,
      "vcpus_used": 1460,
      "volume_eps_quota": 100000,
      "volume_used": 8840
    },
    {
      "enterprise_project_id": "2c049d98-3347-494f-8767-99af6b3aa5f0",
      "enterprise_project_name": "11111",
      "instance_eps_quota": -1,
      "instance_used": 2,
      "ram_eps_quota": -1,
      "ram_used": 384,
      "vcpus_eps_quota": -1,
      "vcpus_used": 54,
      "volume_eps_quota": -1,
      "volume_used": 680
    },
    {
      "enterprise_project_id": "bd91e1eb-2e33-4f17-a8d4-05eb2c805781",
      "enterprise_project_name": "quota_at_gaussdbv5_test",
      "instance_eps_quota": -1,
      "instance_used": 1,
      "ram_eps_quota": -1,
      "ram_used": 1920,
      "vcpus_eps_quota": -1,
      "vcpus_used": 240,
      "volume_eps_quota": -1,
      "volume_used": 480
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
