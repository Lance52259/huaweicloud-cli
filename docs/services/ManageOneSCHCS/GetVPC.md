# GetVPC

根据指定ID查询VPC详情。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --vpc_id
    required    string    path    VPC ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS GetVPC --cli-profile=profileName --vpc_id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2019-01-31 10:58:40",
  "description": null,
  "name": "vpc_9a59",
  "project_id": "64b1a319210c4b2f9cd3295e8ae9fe3a",
  "region_id": "cn-global-2",
  "tenancy": "2019-03-02 15:59:59",
  "user_id": "b15d490e45ce4c7aaf2fae3221552bea",
  "vpc_id": "92ca265f-b5ae-42b9-a98a-831982ac8a6a"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
