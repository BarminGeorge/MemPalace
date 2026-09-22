# Scenarios — Colors (fixed palette of 6)

Scenario: Server generates a colors sequence
  Given the user requests type "colors" with length 5
  When the server creates the round
  Then the API returns 5 tokens each from "red, blue, green, yellow, purple, orange" with repeats allowed

Scenario: User recalls colors correctly
  Given a colors round with expected ["red","blue","red","green","yellow"] is in Recall phase
  When they tap color buttons in order and press "Check"
  Then the app displays "Success" with all slots highlighted green

Scenario: User recalls colors with an error
  Given a colors round with expected ["red","blue","red","green","yellow"] is in Recall phase
  When they submit ["red","blue","green","green","yellow"] and press "Check"
  Then the app displays "Try again" with position 3 highlighted red and the correct color row shown

Scenario: User undoes a color pick
  Given a colors round Recall phase has 2 slots filled
  When they press "Undo"
  Then the app clears the second slot and returns focus to it
