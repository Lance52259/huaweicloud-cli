# RecognizeInsurancePolicy

This API detects and extracts text from images of insurance policies and converts the text into a structured format. This API supports structured information extraction from scanned images and mobile photos of multi-page insurance policies.
For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/insurance-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. OCR allows you to use Enterprise Project Management Service (EPS) to split fees for resources used by different user groups and users.
    To obtain an enterprise project ID, log in to the [Enterprise Project Management Service](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list), click the enterprise project name, and obtain the value of Enterprise-Project-Id on the enterprise project details page.
    For details about how to create an enterprise project, see the user guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --detect_direction
    optional    boolean    body    Whether to align the tilted image. The options are:
    - true: The tilted image will be aligned.
    - false: The tilted image will not be aligned.
    An image tilted to any angle can be aligned. If this parameter is not specified, false is used by default.
    If the image to be recognized is tilted, you are advised to set this parameter to true.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeInsurancePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeInsurancePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_direction": true,
    "image": "string",
    "url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OCR RecognizeInsurancePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.bank_name
    string    Issuing bank
  result.bill_number.words
    string    Recognized text content
  result.bill_number.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.company.words
    string    Recognized text content
  result.company.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.effective_date.words
    string    Recognized text content
  result.effective_date.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.applicant_name.words
    string    Recognized text content
  result.applicant_name.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.applicant_sex.words
    string    Recognized text content
  result.applicant_sex.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.applicant_birthday.words
    string    Recognized text content
  result.applicant_birthday.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.applicant_id_type.words
    string    Recognized text content
  result.applicant_id_type.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.applicant_id_number.words
    string    Recognized text content
  result.applicant_id_number.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurant_list.[N].insurant_name.words
    string    Recognized text content
  result.insurant_list.[N].insurant_name.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurant_list.[N].insurant_sex.words
    string    Recognized text content
  result.insurant_list.[N].insurant_sex.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurant_list.[N].insurant_birthday.words
    string    Recognized text content
  result.insurant_list.[N].insurant_birthday.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurant_list.[N].insurant_id_type.words
    string    Recognized text content
  result.insurant_list.[N].insurant_id_type.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurant_list.[N].insurant_id_number.words
    string    Recognized text content
  result.insurant_list.[N].insurant_id_number.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.beneficiary_list.[N].beneficiary_name.words
    string    Recognized text content
  result.beneficiary_list.[N].beneficiary_name.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.beneficiary_list.[N].beneficiary_type.words
    string    Recognized text content
  result.beneficiary_list.[N].beneficiary_type.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.beneficiary_list.[N].beneficiary_order.words
    string    Recognized text content
  result.beneficiary_list.[N].beneficiary_order.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.beneficiary_list.[N].beneficiary_share.words
    string    Recognized text content
  result.beneficiary_list.[N].beneficiary_share.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurance_list.[N].insurance_name.words
    string    Recognized text content
  result.insurance_list.[N].insurance_name.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurance_list.[N].insurance_period.words
    string    Recognized text content
  result.insurance_list.[N].insurance_period.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurance_list.[N].insurance_amount.words
    string    Recognized text content
  result.insurance_list.[N].insurance_amount.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurance_list.[N].payment_frequency.words
    string    Recognized text content
  result.insurance_list.[N].payment_frequency.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurance_list.[N].payment_period.words
    string    Recognized text content
  result.insurance_list.[N].payment_period.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
  result.insurance_list.[N].payment_amount.words
    string    Recognized text content
  result.insurance_list.[N].payment_amount.location.[N].[N]
    array<integer>    Coordinates of the four identified vertices
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "applicant_id_number": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "214631270006529342"
    },
    "applicant_id_type": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "Policy holder's ID type recognized from the image"
    },
    "applicant_name": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "Policy holder's name recognized from the image"
    },
    "beneficiary_list": [
      {
        "beneficiary_name": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "XXX"
        },
        "beneficiary_order": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Beneficiary sequence recognized from the image"
        },
        "beneficiary_share": null,
        "beneficiary_type": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Beneficiary type recognized from the image"
        }
      }
    ],
    "bill_number": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "192365331963636"
    },
    "company": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "Insurance compony recognized from the image"
    },
    "effective_date": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "Effective date recognized from the image"
    },
    "insurance_list": [
      {
        "insurance_amount": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "RMB50000.00"
        },
        "insurance_name": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Insurance name recognized from the image"
        },
        "insurance_period": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Insurance period recognized from the image"
        },
        "payment_frequency": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Payment frequency recognized from the image"
        },
        "payment_period": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Payment period recognized from the image"
        }
      }
    ],
    "insurant_list": [
      {
        "insurant_id_number": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "XXXXXXXXXXXXXXXX"
        },
        "insurant_id_type": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "The insured's ID type recognized from the image"
        },
        "insurant_name": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Name of the insured recognized from the image"
        },
        "insurant_sex": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "Gender of the insured recognized from the image"
        }
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
