# Scenarios — Numbers (mixed 0..99)

Scenario: Server generates a mixed numbers sequence
  Given the user requests type "numbers" with length 5
  When the server creates the round
  Then the API returns 5 strings each matching "0" to "99" with repeats allowed

Scenario: User recalls numbers correctly
  Given a numbers round with expected ["7","42","3","18","0"] is in Recall phase
  When they fill all 5 cells and press "Check"
  Then the app displays "Success" with all positions highlighted green

Scenario: User recalls numbers with an error
  Given a numbers round with expected ["7","42","3","18","0"] is in Recall phase
  When they submit ["7","42","8","18","0"] and press "Check"
  Then the app displays "Try again" with position 3 highlighted red and the correct answer row shown

Scenario: Numbers check rejects incomplete answer
  Given a numbers round with length 5 is in Recall phase with 4 cells filled
  When they press "Check"
  Then the app keeps the Recall phase displayed with the Check button disabled
