# UpdateJob

更新作业

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/data/jobs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    作业ID
  --action
    required    string    body    更新操作
  --resource_spec
    optional    string    body    资源规格，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口。重启作业时运行重新指定作业使用的资源规格。
```

## 请求示例

```bash
hcloud Octopus UpdateJob --cli-profile=profileName --project_id=value --id=1 --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
