# ListRegionsV4

- 获取用户在该API有调试权限的region列表
- 如果有身份认证信息，会返回租户在各region下的项目列表


- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v4/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --product_short
    required    string    query    产品短名
  --api_name
    optional    string    query    api的英文名
  --info_version
    optional    string    query    yaml的版本信息，用来标记当前api对应的版本
```

## 请求示例

1. 执行 `hcloud APIExplorer ListRegionsV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer ListRegionsV4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "api_name": "value",
    "info_version": "value",
    "product_short": "value"
  }
}
```

```bash
hcloud APIExplorer ListRegionsV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  regions.[N].name
    string    region名字
  regions.[N].name_cn
    string    region中文名
  regions.[N].region_id
    string    区域id
  regions.[N].has_permission
    boolean    用户是否有权限调用当前region下的API
  regions.[N].projects.project_id
    string    项目id
  regions.[N].projects.name
    string    项目名称
  regions.[N].projects.sub_projects.[N].project_id
    string    子项目id
  regions.[N].projects.sub_projects.[N].name
    string    子项目名称
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 5,
  "regions": [
    {
      "has_permission": false,
      "name": "br-iaas-odin1",
      "name_cn": "苏州-奥丁",
      "projects": {
        "name": "br-iaas-odin1",
        "project_id": "06057683af00d5762f2fc002c6fb95c9",
        "sub_projects": [
          {
            "name": "br-iaas-odin1_sdk",
            "project_id": "069a4de03780d2452fd2c00273504cf0"
          },
          {
            "name": "br-iaas-odin1_tempest_1",
            "project_id": "069a4d980600d5a22fc1c002ed308277"
          }
        ]
      },
      "region_id": "br-iaas-odin1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "The system is busy. Please try again later"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Token expired."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
