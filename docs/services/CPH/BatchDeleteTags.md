# BatchDeleteTags

批量删除标签。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST 01 /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID。
  --resource_type
    required    string    path    资源类型。
    
    - cph-server，云手机服务器
    [- elastic-cloud-phone, 弹性云手机实例](tag:hws_test)
  --action
    required    string    body    操作标识。
    - delete：删除
  --tags.[N].key
    required    string    body    键。
    
    - 最大长度127个unicode字符。         
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，不能以_sys_开头。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
  --tags.[N].value
    required    string    body    值列表。
    
    - 每个值最大长度255个unicode字符。
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，但首尾不能含有空格。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
```

## 请求示例

1. 执行 `hcloud CPH BatchDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH BatchDeleteTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CPH BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
