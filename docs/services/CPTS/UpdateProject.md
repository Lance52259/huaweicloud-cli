# UpdateProject

修改工程

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/test-suites/{{test_suite_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
  --id
    required    integer    body    工程id
  --name
    required    string    body    工程名称
  --description
    optional    string    body    工程描述
  --external_params
    optional    object    body    扩展参数
  --source
    optional    integer    body    来源（0-PerfTest；2-CloudTest）
  --variables_no_file.[N]
    optional    array<string>    body    导入工程时，缺失的存在于变量文件中的变量
```

## 请求示例

1. 执行 `hcloud CPTS UpdateProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS UpdateProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "external_params": "value",
    "id": 1,
    "name": "value",
    "source": 1,
    "variables_no_file": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS UpdateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
