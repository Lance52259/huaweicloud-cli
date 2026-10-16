# BatchAssociateClassificationToEntities

批量资产关联分类：只支持对数据表的列和OBS对象添加分类

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/entities/classification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --classification.name
    required    string    body    分类名称
  --guids.[N]
    required    array<string>    body    数据资产list
  --classification.create_time
    optional    number    body    分类创建时间
  --classification.create_user
    optional    string    body    分类创建者
  --classification.description
    optional    string    body    分类描述
  --classification.guid
    optional    string    body    分类的guid标志
  --classification.update_time
    optional    number    body    分类更新时间
  --classification.update_user
    optional    string    body    分类更新者
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchAssociateClassificationToEntities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchAssociateClassificationToEntities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "classification": {
      "create_time": 1,
      "create_user": "value",
      "description": "value",
      "guid": "value",
      "name": "value",
      "update_time": 1,
      "update_user": "value"
    },
    "guids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchAssociateClassificationToEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
