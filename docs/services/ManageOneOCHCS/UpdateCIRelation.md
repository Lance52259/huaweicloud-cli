# UpdateCIRelation

创建关系时，两个关联的资源类型必须属于同一category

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
- 请求方式：`PUT /rest/cmdb/v1/relations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cardinality
    required    integer    body    基数类型：1{1:1},2{1:N},3{M:1}:4{M:N}
  --name
    required    string    body    关系类型标识，字母或下划线开头，支持数字字母下划线，最大长度60
  --sourceClassName
    required    string    body    源端资源类型的标示
  --sourceRemark.en_US
    required    string    body    英文信息
  --sourceRemark.zh_CN
    required    string    body    中文信息
  --targetClassName
    required    string    body    目的端资源类型的标示
  --targetRemark.en_US
    required    string    body    英文信息
  --targetRemark.zh_CN
    required    string    body    中文信息
  --preset
    optional    boolean    body    是否预置模型，创建时不需要。
  --sourceReportAttrName
    optional    string    body    源端上报关系的字段名称，源端上报资源信息时使用该字段上报关系，字母或下划线开头，支持数字字母下划线，最大长度60
  --targetReportAttrName
    optional    string    body    目的端上报关系的字段名称，目的端上报资源信息时使用该字段上报关系，字母或下划线开头，支持数字字母下划线，最大长度60
  --type
    optional    string    body    关系类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS UpdateCIRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateCIRelation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cardinality": 1,
    "name": "value",
    "preset": true,
    "sourceClassName": "value",
    "sourceRemark": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "sourceReportAttrName": "value",
    "targetClassName": "value",
    "targetRemark": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "targetReportAttrName": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS UpdateCIRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
