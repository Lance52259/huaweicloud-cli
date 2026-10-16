# CountMultiCloudResources

查询用户在云厂商（阿里云、AWS、Azure和HCS）的资源总数。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/multicloud-resources/count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vendor
    required    string    query    **参数解释：**
    云厂商类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - AWS：亚马逊。
    - AZURE：微软。
    - ALI：阿里云。
    - HCS：Huawei Cloud Stack。
    **默认取值：**
    不涉及。
  --name_list
    optional    array<string>    query    **参数解释：**
    资源名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    列表，可参考：裸金属服务器BMS。
    **默认取值：**
    不涉及。
  --region_id_list
    optional    array<string>    query    **参数解释：**
    关联的区域region的id组成的列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --resource_id_list
    optional    array<string>    query    **参数解释：**
    用户选择的资源id组成的列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    资源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源类型较多，根据实际业务选择资源类型、常用资源类型如下：
    - cloudservers：弹性云服务器。
    - servers：裸金属服务器。
    - clusters：云容器引擎。
    - instances：云数据库。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC CountMultiCloudResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CountMultiCloudResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "name_list": [
      "value1"
    ],
    "region_id_list": [
      "value1"
    ],
    "resource_id_list": [
      "value1"
    ],
    "type": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC CountMultiCloudResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    integer    **参数解释：**
    云资源数量。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
