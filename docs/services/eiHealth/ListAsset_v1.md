# ListAsset

获取资产列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/assets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scope
    required    string    query    查询范围，支持PUBLIC/INTERNAL/SELF
  --categories
    optional    string    query    资产类别，支持IMAGE/APP/WORKFLOW/DATASET，支持查询多个，以','分割
  --key_word
    optional    string    query    关键字，支持在资产名、资产标题、短描述、长描述中搜索
  --labels
    optional    string    query    标签，支持查询多个，以','分割
  --limit
    optional    integer    query    返回记录限制
  --offset
    optional    integer    query    偏移量
  --publishers
    optional    string    query    发布者，支持查询多个，以','分割
  --vendor_ids
    optional    string    query    供应商，支持查询多个，以','分割
```

## 请求示例

1. 执行 `hcloud eiHealth ListAsset/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListAsset/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "categories": "value",
    "key_word": "value",
    "labels": "value",
    "limit": 1,
    "offset": 1,
    "publishers": "value",
    "scope": "value",
    "vendor_ids": "value"
  }
}
```

```bash
hcloud eiHealth ListAsset/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    资产总数
  assets.[N].id
    string    资产id
  assets.[N].category
    string    类别
  assets.[N].domain
    string    **参数解释**：
    领域。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  assets.[N].name
    string    资产名
  assets.[N].title
    string    资产展示名
  assets.[N].labels.[N]
    array<string>    资产标签列表
  assets.[N].picture
    string    资产封面图访问链接
  assets.[N].vendor_id
    string    供应商id
  assets.[N].versions.[N].version
    string    资产版本号
  assets.[N].versions.[N].publisher
    string    发布者
  assets.[N].versions.[N].description
    string    资产长描述
  assets.[N].versions.[N].summary
    string    资产短描述
  assets.[N].versions.[N].license
    string    许可证
  assets.[N].versions.[N].status
    string    资产状态
  assets.[N].versions.[N].failed_reason
    string    资产发布失败原因
  assets.[N].versions.[N].labels.[N]
    array<string>    资产标签列表
  assets.[N].versions.[N].picture
    string    资产封面图访问链接
  assets.[N].versions.[N].create_time
    string    创建时间
  assets.[N].versions.[N].update_time
    string    更新时间
  assets.[N].create_time
    string    创建时间
  assets.[N].update_time
    string    更新时间
  assets.[N].stars
    integer    收藏数
  assets.[N].subscribes
    integer    订阅数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assets": [
    {
      "category": "WORKFLOW",
      "create_time": "2021-09-07T05:44:28Z",
      "id": "aa78f595-5acb-4be8-b277-229be335633a",
      "labels": [
        "molecular docking",
        "drug discovery",
        "smallMolecularChemicals"
      ],
      "name": "Docking Summary",
      "picture": "https://eihealth.obs.cn-north-4.huawei.com:443/assets/metadata/picture.png",
      "stars": 0,
      "subscribes": 1,
      "title": "Docking Summary",
      "update_time": "2021-09-07T05:44:28Z",
      "vendor_id": "00000000000000000000000000000000",
      "versions": [
        {
          "create_time": "2021-09-07T05:44:28Z",
          "description": "desc",
          "failed_reason": "internal error",
          "labels": [
            "molecular docking",
            "drug discovery",
            "smallMolecularChemicals"
          ],
          "license": "",
          "picture": "https://eihealth.obs.cn-north-4.huawei.com:443/assets/metadata/picture.png",
          "publisher": "EIHealth",
          "status": "NORMAL",
          "summary": "summary",
          "update_time": "2021-09-07T05:44:28Z",
          "version": "1.0.0"
        }
      ]
    }
  ],
  "count": 15
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
