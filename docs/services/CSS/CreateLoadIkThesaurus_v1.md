# CreateLoadIkThesaurus

该接口用于加载存放于OBS的自定义词库。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/thesaurus`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS CreateLoadIkThesaurus/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "test-bucket",
    "extra_main_object": "word/extraMain.txt",
    "extra_stop_object": "word/extraStop.txt",
    "main_object": "word/main.dic",
    "static_main_object": "word/staticMain.txt",
    "static_stop_object": "word/staticStop.txt",
    "stop_object": "word/stop.dic",
    "synonym_object": "word/synonym.dic"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
