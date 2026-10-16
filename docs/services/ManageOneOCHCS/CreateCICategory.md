# CreateCICategory

创建的资源分类必须从属于某一顶级资源分类，顶级分类都已预置

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|5 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v1/categories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --displayName.en_US
    required    string    body    英文信息
  --displayName.zh_CN
    required    string    body    中文信息
  --key
    required    string    body    key，category的唯一标识,最大长度200
  --parentKey
    required    string    body    父级category的Key,最大长度200
  --id
    optional    integer    body    资源分类ID，创建时不需要
  --preset
    optional    boolean    body    是否为预置分组，创建时不需要
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateCICategory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateCICategory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "displayName": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "id": 1,
    "key": "value",
    "parentKey": "value",
    "preset": true
  }
}
```

```bash
hcloud ManageOneOCHCS CreateCICategory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
