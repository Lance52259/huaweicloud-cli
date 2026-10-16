# AssociateClassificationToEntity

将一个分类关联到一个或多个指定guid的资产上

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/entities/guid/{{guid}}/classification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --guid
    required    string    path    资产标识guid
  --name
    required    string    body    分类名称
  --create_time
    optional    number    body    分类创建时间
  --create_user
    optional    string    body    分类创建者
  --description
    optional    string    body    分类描述
  --guid
    optional    string    body    分类的guid标志
  --update_time
    optional    number    body    分类更新时间
  --update_user
    optional    string    body    分类更新者
```

## 请求示例

1. 执行 `hcloud DataArtsStudio AssociateClassificationToEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio AssociateClassificationToEntity --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "create_time": 1,
    "create_user": "value",
    "description": "value",
    "guid": "value",
    "name": "value",
    "update_time": 1,
    "update_user": "value"
  },
  "path": {
    "guid": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio AssociateClassificationToEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
