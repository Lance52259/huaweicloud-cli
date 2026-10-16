# ListAllEnums

查询枚举列表。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v1/enums`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListAllEnums --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enums": [
    {
      "createTime": 1558405864546,
      "description": "true or false",
      "descriptionEnUs": null,
      "details": [
        {
          "description": null,
          "descriptionEnUs": null,
          "enumId": "07BEAF1A44EA4AB6857791F2CAACD368",
          "hide": false,
          "id": "1973D4A5674B49B78C118BC5A624A507",
          "name": "yes",
          "nameEnUs": "True",
          "paramSeq": 0,
          "value": "true"
        },
        {
          "description": null,
          "descriptionEnUs": null,
          "enumId": "07BEAF1A44EA4AB6857791F2CAACD368",
          "hide": false,
          "id": "85242AD901D74A0BB922FCFF7129A2C0",
          "name": "no",
          "nameEnUs": "False",
          "paramSeq": 0,
          "value": "false"
        }
      ],
      "enumType": null,
      "id": "07BEAF1A44EA4AB6857791F2CAACD368",
      "name": "whether",
      "nameEnUs": null,
      "updateTime": 1558405864546,
      "updateUser": null
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
