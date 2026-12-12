# Runtime Release Summary

## Release

| Property      | Value                                                                |
|---------------|----------------------------------------------------------------------|
| Tag           | `${RELEASE_TAG}`                                                     |
| Version       | `${RELEASE_VERSION}`                                                 |
| Source commit | `${SOURCE_SHA}`                                                      |
| Run           | [${RUN_ID}](https://github.com/${REPOSITORY}/actions/runs/${RUN_ID}) |

## Release Stages

| Stage                           | Status                              |
|---------------------------------|-------------------------------------|
| Validate release tag and source | ${VALIDATE_STATUS_DISPLAY}          |
| Run unit tests                  | ${UNIT_TESTS_STATUS_DISPLAY}        |
| Build test image                | ${TEST_IMAGE_STATUS_DISPLAY}        |
| Run integration tests           | ${INTEGRATION_TESTS_STATUS_DISPLAY} |
| Build and publish images        | ${PUBLISH_STATUS_DISPLAY}           |
| Promote release images          | ${PROMOTE_STATUS_DISPLAY}           |
| Verify published release        | ${VERIFY_STATUS_DISPLAY}            |
