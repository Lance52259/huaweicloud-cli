# CreateLoadIkThesaurus

该接口用于加载存放于OBS的自定义词库。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/thesaurus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定配置自定义词库的集群ID。
  --bucket_name
    required    string    body    词库文件存放的OBS桶（桶类型必须为标准存储或者低频存储，不支持归档存储）。
  --extra_main_object
    optional    string    body    同义词词库文件，必须为UTF-8无BOM编码的文本文件，一行一组分词，文件大小最大支持100M。
  --extra_stop_object
    optional    string    body    同义词词库文件，必须为UTF-8无BOM编码的文本文件，一行一组分词，文件大小最大支持100M。
  --main_object
    optional    string    body    主词库文件对象，必须为UTF-8无BOM编码的文本文件，一行一个分词，文件大小最大支持100M。
    main_object, stop_object, synonym_object三个参数至少要填写一个。
    
    >一次只能加载一个主词库，不支持同时加载多个主词库。
  --static_main_object
    optional    string    body    同义词词库文件，必须为UTF-8无BOM编码的文本文件，一行一组分词，文件大小最大支持100M。
  --static_stop_object
    optional    string    body    同义词词库文件，必须为UTF-8无BOM编码的文本文件，一行一组分词，文件大小最大支持100M。
  --stop_object
    optional    string    body    停词词库文件对象，必须为UTF-8无BOM编码的文本文件，一行一个分词，文件大小最大支持100M。
    
    main_object, stop_object, synonym_object三个参数至少要填写一个。
  --synonym_object
    optional    string    body    同义词词库文件，必须为UTF-8无BOM编码的文本文件，一行一组分词，文件大小最大支持100M。
    
    main_object, stop_object, synonym_object三个参数至少要填写一个。
```

## 请求示例

1. 执行 `hcloud CSS CreateLoadIkThesaurus/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_name": "value",
    "extra_main_object": "value",
    "extra_stop_object": "value",
    "main_object": "value",
    "static_main_object": "value",
    "static_stop_object": "value",
    "stop_object": "value",
    "synonym_object": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
