# ShowAsset

查询资产详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/assets/{{asset_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产id
```

## 请求示例

```bash
hcloud eiHealth ShowAsset/v1 --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资产id
  category
    string    类别
  domain
    string    **参数解释**：
    领域。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  name
    string    资产名
  title
    string    资产展示名
  labels.[N]
    array<string>    资产标签列表
  picture
    string    资产封面图访问链接
  vendor_id
    string    供应商id
  versions.[N].version
    string    资产版本号
  versions.[N].publisher
    string    发布者
  versions.[N].description
    string    资产长描述
  versions.[N].summary
    string    资产短描述
  versions.[N].license
    string    许可证
  versions.[N].status
    string    资产状态
  versions.[N].failed_reason
    string    资产发布失败原因
  versions.[N].labels.[N]
    array<string>    资产标签列表
  versions.[N].picture
    string    资产封面图访问链接
  versions.[N].create_time
    string    创建时间
  versions.[N].update_time
    string    更新时间
  create_time
    string    创建时间
  update_time
    string    更新时间
  stars
    integer    收藏数
  subscribes
    integer    订阅数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
