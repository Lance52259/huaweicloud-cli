# AddV2TenantImageVersion

为已有镜像添加新版本。用户通过该接口为已注册的镜像添加新的版本。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/images/{{image_id}}/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    **参数解释**：镜像ID。可通过[查询自定义镜像列表]获取镜像ID(ListV2TenantImages.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --category
    required    string    body    **参数解释**：自定义镜像的分类。
    **约束限制**：不涉及。
    **取值范围**：
      - RAY_BASIC：基于Ray构建的自定义镜像。
      - SPARK_JOB：基于SparkJob构建的自定义镜像。
      - SPARK_SQL：基于SparkSql构建的自定义镜像。
      - FLINK_JOB：基于FlinkJob构建的自定义镜像。
      - AURA_JOB：基于AuraJobV2构建的自定义镜像。
    **默认取值**：不涉及。
  --image_url
    required    string    body    **参数解释**：自定义镜像的URL地址，由镜像仓库地址、镜像命名空间、镜像名称和镜像版本组成。
    **约束限制**：不涉及。
    **取值范围**：由大小写英文字母、数字、小数点(.)、斜杠(/)、冒号(:)、下划线(_)和连字符(-)组成的容器镜像地址。长度为1~2000个字符。
    **默认取值**：不涉及。
  --type
    required    string    body    **参数解释**：版本类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STABLE：稳定版本。
      - RECOMMEND：推荐版本。
      - BETA：测试版本。
    **默认取值**：不涉及。
  --architectures.[N]
    optional    array<string>    body    **参数解释**：镜像支持的架构列表，取值包括：x86_64（x86架构）、aarch64（ARM架构），未传入该参数时默认为x86_64。
    **约束限制**：不涉及。
  --base_image_id
    optional    string    body    **参数解释**：基础镜像ID，可通过[查询自定义镜像列表](ListV2TenantImages.xml)获取镜像ID。
    **约束限制**：Spark类型镜像必填。
    **取值范围**：支持英文字母、数字及中划线，长度0~64个字符。
    **默认取值**：不涉及。
  --base_image_version_id
    optional    string    body    **参数解释**：基础镜像版本ID，可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：当镜像分类为Spark类型时此字段必填，其余情况可选。
    **取值范围**：支持英文字母、数字及中划线，长度0~64个字符。
    **默认取值**：不涉及。
  --container_softwares.[N].name
    optional    string    body    **参数解释**：软件名称。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、下划线和连字符，2~32个字符。
    **默认取值**：不涉及。
  --container_softwares.[N].version
    optional    string    body    **参数解释**：软件版本。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、下划线和连字符，2~32个字符。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：自定义镜像的描述。
    **约束限制**：不涉及。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~2000个字符。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake AddV2TenantImageVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake AddV2TenantImageVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "architectures": [
      {}
    ],
    "base_image_id": "value",
    "base_image_version_id": "value",
    "category": "value",
    "container_softwares": [
      {
        "name": "value",
        "version": "value"
      }
    ],
    "description": "value",
    "image_url": "value",
    "type": "value"
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake AddV2TenantImageVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
