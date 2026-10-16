# ListQuotas

查询租户配额

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud FunctionGraph ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].quota
    integer    函数配额限制。
  quotas.resources.[N].used
    integer    已使用的配额。
  quotas.resources.[N].type
    string    资源类型。
    fgs_func_scale_down_timeout：v1版本函数的实例闲置释放时间
    fgs_func_occurs：v1版本函数为实例数配额, v2版本函数为预留实例配额
    fgs_func_pat_idle_time：vpc函数的pat闲置释放时间
    fgs_func_num：用户函数数量配额
    fgs_func_code_size：用户函数总代码大小配额
    fgs_workflow_num：用户函数流数量配额
    fgs_on_demand_instance_limit：v2版本函数单函数最大实例数配额
    fgs_func_qos_limit 用户函数实例数配额
  quotas.resources.[N].unit
    string    资源的计数单位。fgs_func_code_size,单位为MB,其他场景无单位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 60,
        "type": "fgs_func_scale_down_timeout",
        "used": 3
      },
      {
        "quota": 100,
        "type": "fgs_func_occurs",
        "used": 22
      },
      {
        "quota": 100,
        "type": "fgs_func_pat_idle_time",
        "used": 22
      },
      {
        "quota": 100,
        "type": "fgs_func_num",
        "used": 22
      },
      {
        "quota": 10240,
        "type": "fgs_func_code_size",
        "unit": "MB",
        "used": 22
      },
      {
        "quota": 512,
        "type": "fgs_workflow_num",
        "used": 22
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
