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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS CreateCICategory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateCICategory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS CreateCICategory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
