# ListPublicScripts

获取公共脚本列表，分页逻辑：采用limit+marker方式，提高分页效率。用自增id作为marker参数。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/public-scripts`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --limit
    required    integer    query    分页参数：每页返回记录个数限制
  --marker
    optional    integer    query    分页参数：上一页最后一个记录id
  --name
    optional    string    query    脚本名（精确搜索）
  --name_like
    optional    string    query    脚本名（只支持右模糊搜索）
  --risk_level
    optional    string    query    风险等级
    LOW：低风险
    MEDIUM：中风险
    HIGH：高风险
  --type
    optional    string    query    脚本类型
    SHELL：shell脚本
    PYTHON：python脚本
    BAT：bat脚本
```

## 请求示例

1. 执行 `hcloud COC ListPublicScripts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListPublicScripts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "marker": 1,
    "name": "value",
    "name_like": "value",
    "risk_level": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ListPublicScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    总条数
  data.data.[N].id
    integer    脚本自增id
  data.data.[N].script_uuid
    string    脚本uuid
  data.data.[N].name
    string    脚本名称
  data.data.[N].type
    string    脚本类型
    SHELL:shell脚本
    PYTHON:python脚本
    BAT:bat脚本
  data.data.[N].status
    string    脚本状态
  data.data.[N].gmt_created
    integer    创建时间
  data.data.[N].description
    string    脚本描述：
    根据X-Language(X-Language)	进行国际化
  data.data.[N].properties.risk_level
    string    风险等级
    LOW:低风险
    MEDIUM:中风险
    HIGH:高风险
  data.data.[N].properties.version
    string    脚本版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": [
      {
        "description": "Public scripts: Script for changing the password of the ECS administrator account. (Linux shell version)",
        "gmt_created": 1691750512367,
        "id": 12,
        "name": "echotest",
        "properties": {
          "risk_level": "LOW",
          "version": "v1.0.0"
        },
        "script_uuid": "SC2023082920065102fc49ec0",
        "status": "APPROVED",
        "type": "SHELL"
      }
    ],
    "total": 37
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
