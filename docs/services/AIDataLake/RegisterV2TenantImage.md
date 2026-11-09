# RegisterV2TenantImage

注册自定义镜像。用户通过该接口将外部镜像仓库中的镜像注册到租户中，以便后续使用。与[添加自定义镜像版本](AddV2ImageVersion.xml)接口配合完成镜像版本的添加。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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
  --category
    required    string    body    **参数解释**：自定义镜像分类。
    **取值范围**：
      - RAY_BASIC：基于Ray构建的自定义镜像。
      - SPARK_JOB：基于SparkJob构建的自定义镜像。
      - SPARK_SQL：基于SparkSql构建的自定义镜像。
      - FLINK_JOB：基于FlinkJob构建的自定义镜像。
      - AURA_JOB：基于AuraJobV2构建的自定义镜像。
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

执行 `hcloud AIDataLake RegisterV2TenantImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake RegisterV2TenantImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "architectures": [
      {}
    ],
    "base_image_id": "string",
    "base_image_version_id": "string",
    "category": {},
    "container_softwares": [
      {
        "name": "jdk",
        "version": "1.8"
      }
    ],
    "description": "string",
    "image_url": "string",
    "type": "STABLE"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake RegisterV2TenantImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_id
    string    **参数解释**：镜像ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  category
    string    **参数解释**：镜像分类。
    **取值范围**：
      - RAY_BASIC：基于Ray构建的自定义镜像。
      - SPARK_JOB：基于SparkJob构建的自定义镜像。
      - SPARK_SQL：基于SparkSql构建的自定义镜像。
      - FLINK_JOB：基于FlinkJob构建的自定义镜像。
      - AURA_JOB：基于AuraJobV2构建的自定义镜像。
  category
    string    **参数解释**：自定义镜像分类。
    **取值范围**：
      - RAY_BASIC：基于Ray构建的自定义镜像。
      - SPARK_JOB：基于SparkJob构建的自定义镜像。
      - SPARK_SQL：基于SparkSql构建的自定义镜像。
      - FLINK_JOB：基于FlinkJob构建的自定义镜像。
      - AURA_JOB：基于AuraJobV2构建的自定义镜像。
  image_registry
    string    **参数解释**：镜像域名。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度0~255个字符。
  image_namespace
    string    **参数解释**：镜像命名空间。
    **取值范围**：由英文字母、数字、中划线和下划线组成，长度0~64个字符。
  image_name
    string    **参数解释**：镜像名。
    **取值范围**：由中文字符、英文字母、数字、中划线和下划线组成，长度0~128个字符。
  visibility
    string    **参数解释**：可见性。
    **取值范围**：
      - PRIVATE：私有。用户自己创建的。
      - PUBLIC：公共。查询所有公共的，包括其他用户创建的。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": {},
  "image_id": "string",
  "image_name": "string",
  "image_namespace": "string",
  "image_registry": "string",
  "visibility": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
