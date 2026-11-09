# SaveTtscVocabularyConfigs

该接口用于修改TTS租户级自定义读法配置。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/ttsc/vocabulary-configs/{{vocabulary_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --vocabulary_id
    required    string    path    自定义读法id
  --type
    required    string    body    支持配置的自定义读法类型。当前读法类型会映射为SSML标签，详见[文本驱动SSML定义](metastudio_02_0038.xml)。
    
    包含如下选项：
    * CHINESE_G2P：拼音
    * PHONETIC_SYMBOL：音标
    * CONTINUUM：连读
    * ALIAS：别名
    * SAY_AS：数字/英文的读法。不同value值有不同的读法，详情如下所示。
      数字的读法包括：
      - date：读日期
      - number：读数字
      - figure：读数值
      - telephone：读电话
    
      英文的读法包括：
      - spell：读字母
      - english：读单词
  --group_id
    optional    string    body    分组id
  --key
    optional    string    body    原始词。
  --value
    optional    string    body    自定义读法。其中，音标的读法请参考[词典](https://www.youdao.com/)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio SaveTtscVocabularyConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio SaveTtscVocabularyConfigs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_id": "098848hd90247b5e90247b5e322213",
    "key": "同行",
    "type": "CHINESE_G2P",
    "value": "tong2 xing2"
  },
  "path": {
    "project_id": "value",
    "vocabulary_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio SaveTtscVocabularyConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    配置项id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "efc5300ecdba4ea48d1ff13a9d907bc0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
