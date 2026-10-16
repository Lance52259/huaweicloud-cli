# ShowAssetVersion

查询资产版本详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/assets/{{asset_id}}/versions/{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产id
  --version
    required    string    path    version
```

## 请求示例

```bash
hcloud eiHealth ShowAssetVersion/v1 --cli-profile=profileName --project_id=value --asset_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资产id
  name
    string    资产名
  title
    string    资产展示名
  category
    string    类别
  labels.[N]
    array<string>    资产标签列表
  vendor_id
    string    供应商id
  version.version
    string    资产版本号
  version.publisher
    string    发布者
  version.description
    string    资产长描述
  version.summary
    string    资产短描述
  version.license
    string    许可证
  version.status
    string    资产状态
  version.failed_reason
    string    资产发布失败原因
  version.labels.[N]
    array<string>    资产标签列表
  version.picture
    string    资产封面图访问链接
  version.create_time
    string    创建时间
  version.update_time
    string    更新时间
  create_time
    string    创建时间
  update_time
    string    更新时间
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
  "title": "Docking Summary",
  "update_time": "2021-09-07T05:44:28Z",
  "vendor_id": "00000000000000000000000000000000",
  "version": {
    "create_time": "2021-09-07T05:44:28Z",
    "description": "desc",
    "license": "",
    "publisher": "EIHealth",
    "status": "NORMAL",
    "summary": "summary",
    "update_time": "2021-09-07T05:44:28Z",
    "version": "1.0.0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
