# UpdateGaussMySqlQuotas

修改指定企业项目的资源配额。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --quota_list.[N].enterprise_project_id
    required    string    body    企业项目ID。
  --quota_list.[N].instance_quota
    optional    integer    body    实例个数配额。取值范围0~100000。(如果已经存在实例，应该大于已经存在的实例个数)
  --quota_list.[N].ram_quota
    optional    integer    body    内存使用配额，单位为GB。取值范围0~2147483646。(如果已经存在实例，应该大于已经占用的内存数)
  --quota_list.[N].vcpus_quota
    optional    integer    body    CPU核数配额。取值范围0~2147483646。(如果已经存在实例，应该大于已经占用的cpu个数)
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateGaussMySqlQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateGaussMySqlQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "quota_list": [
      {
        "enterprise_project_id": "value",
        "instance_quota": 1,
        "ram_quota": 1,
        "vcpus_quota": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateGaussMySqlQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota_list.[N].enterprise_project_id
    string    企业项目ID。
  quota_list.[N].instance_quota
    integer    实例个数配额。取值范围0~100000。(如果已经存在实例，应该大于已经存在的实例个数)
  quota_list.[N].vcpus_quota
    integer    CPU核数配额。取值范围0~2147483646。(如果已经存在实例，应该大于已经占用的cpu个数)
  quota_list.[N].ram_quota
    integer    内存使用配额，单位为GB。取值范围0~2147483646。(如果已经存在实例，应该大于已经占用的内存数)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota_list": [
    {
      "enterprise_project_id": "0",
      "instance_quota": 20,
      "ram_quota": 40,
      "vcpus_quota": 20
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
