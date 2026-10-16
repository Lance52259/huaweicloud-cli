# DeleteIsolatedFile

删除已隔离文件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`DELETE /v5/{{project_id}}/event/isolated-file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --data_list.[N].file_attr
    required    string    body    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  --data_list.[N].file_hash
    required    string    body    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  --data_list.[N].file_path
    required    string    body    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  --data_list.[N].host_id
    required    string    body    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
```

## 请求示例

1. 执行 `hcloud HSS DeleteIsolatedFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS DeleteIsolatedFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_list": [
      {
        "file_attr": "value",
        "file_hash": "value",
        "file_path": "value",
        "host_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS DeleteIsolatedFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
